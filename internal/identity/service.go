package identity

import (
	"errors"
	"strings"
	"time"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type UserRepository interface {
	FindUserByEmail(string) (User, error)
}

type AuditEvent struct {
	Action    string
	ActorID   string
	OccurredAt time.Time
}

type AuditSink interface {
	Record(AuditEvent) error
}

type AuthService struct {
	users UserRepository
	sessions SessionRepository
	audit AuditSink
	sessionTTL time.Duration
	secureCookies bool
	now func() time.Time
}

type LoginResult struct {
	User User
	Credentials SessionCredentials
}

func NewAuthService(users UserRepository, sessions SessionRepository, audit AuditSink, sessionTTL time.Duration, secureCookies bool, now func() time.Time) (*AuthService, error) {
	if users == nil || sessions == nil || audit == nil || sessionTTL <= 0 {
		return nil, errors.New("user repository, session repository, audit sink, and positive session TTL are required")
	}
	if now == nil {
		now = time.Now
	}
	return &AuthService{users: users, sessions: sessions, audit: audit, sessionTTL: sessionTTL, secureCookies: secureCookies, now: now}, nil
}

func (s *AuthService) Login(email, password string) (LoginResult, error) {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return LoginResult{}, ErrInvalidCredentials
	}
	user, err := s.users.FindUserByEmail(normalized)
	if err != nil || user.Disabled {
		return LoginResult{}, ErrInvalidCredentials
	}
	valid, err := VerifyPassword(user.PasswordHash, password)
	if err != nil || !valid {
		return LoginResult{}, ErrInvalidCredentials
	}
	now := s.now().UTC()
	session, credentials, err := NewSession(user.ID, now, s.sessionTTL)
	if err != nil {
		return LoginResult{}, err
	}
	if err := s.sessions.CreateSession(session); err != nil {
		return LoginResult{}, err
	}
	if err := s.audit.Record(AuditEvent{Action: "identity.login_succeeded", ActorID: user.ID, OccurredAt: now}); err != nil {
		_ = s.sessions.DeleteSession(session.TokenHash)
		return LoginResult{}, errors.New("unable to complete authentication")
	}
	user.Email = normalized
	return LoginResult{User: user.Clone(), Credentials: credentials}, nil
}

func (s *AuthService) ResolveSession(token string) (Session, error) {
	if strings.TrimSpace(token) == "" {
		return Session{}, ErrSessionNotFound
	}
	session, err := s.sessions.FindSession(tokenDigest(token))
	if err != nil || !session.ExpiresAt.After(s.now()) {
		return Session{}, ErrSessionNotFound
	}
	return session, nil
}

func (s *AuthService) Logout(token string) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}
	return s.sessions.DeleteSession(tokenDigest(token))
}

func (s *AuthService) SecureCookies() bool {
	return s.secureCookies
}
