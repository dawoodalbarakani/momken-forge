package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"time"
)

var ErrSessionNotFound = errors.New("session not found")

type Session struct {
	TokenHash [32]byte
	CSRFHash  [32]byte
	UserID    string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type SessionRepository interface {
	CreateSession(Session) error
	FindSession([32]byte) (Session, error)
	DeleteSession([32]byte) error
}

type SessionCredentials struct {
	Token     string
	CSRFToken string
	ExpiresAt time.Time
}

func newOpaqueToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func tokenDigest(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}

func csrfDigest(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}

func VerifyCSRF(expectedHash [32]byte, presented string) bool {
	actual := csrfDigest(presented)
	return subtle.ConstantTimeCompare(actual[:], expectedHash[:]) == 1
}

func NewSession(userID string, now time.Time, ttl time.Duration) (Session, SessionCredentials, error) {
	if userID == "" || ttl <= 0 {
		return Session{}, SessionCredentials{}, errors.New("user ID and positive session TTL are required")
	}
	token, err := newOpaqueToken()
	if err != nil {
		return Session{}, SessionCredentials{}, err
	}
	csrf, err := newOpaqueToken()
	if err != nil {
		return Session{}, SessionCredentials{}, err
	}
	expires := now.Add(ttl)
	session := Session{
		TokenHash: tokenDigest(token),
		CSRFHash: csrfDigest(csrf),
		UserID: userID,
		CreatedAt: now.UTC(),
		ExpiresAt: expires.UTC(),
	}
	return session, SessionCredentials{Token: token, CSRFToken: csrf, ExpiresAt: expires.UTC()}, nil
}

func SessionFromRequest(r *http.Request) (string, error) {
	cookie, err := r.Cookie("momken_session")
	if err != nil || cookie.Value == "" {
		return "", ErrSessionNotFound
	}
	return cookie.Value, nil
}

func SetSessionCookie(w http.ResponseWriter, credentials SessionCredentials, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name: "momken_session", Value: credentials.Token, Path: "/",
		Expires: credentials.ExpiresAt, MaxAge: int(time.Until(credentials.ExpiresAt).Seconds()),
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

func ClearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name: "momken_session", Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}
