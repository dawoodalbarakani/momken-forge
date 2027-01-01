package identity

import (
	"errors"
	"testing"
	"time"
)

type testUsers struct { user User; err error }
func (r testUsers) FindUserByEmail(email string) (User, error) {
	if r.err != nil { return User{}, r.err }
	if email != r.user.Email { return User{}, ErrUserNotFound }
	return r.user.Clone(), nil
}

type testSessions struct { values map[[32]byte]Session }
func (r *testSessions) CreateSession(s Session) error { r.values[s.TokenHash] = s; return nil }
func (r *testSessions) FindSession(k [32]byte) (Session, error) { s, ok := r.values[k]; if !ok { return Session{}, ErrSessionNotFound }; return s, nil }
func (r *testSessions) DeleteSession(k [32]byte) error { delete(r.values, k); return nil }

type testAudit struct { events []AuditEvent; err error }
func (a *testAudit) Record(e AuditEvent) error { if a.err != nil { return a.err }; a.events = append(a.events, e); return nil }

func TestLoginCreatesOpaqueSessionAndAuditsSuccess(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil { t.Fatal(err) }
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	sessions := &testSessions{values: map[[32]byte]Session{}}
	audit := &testAudit{}
	service, err := NewAuthService(testUsers{user: User{ID:"user-1", Email:"admin@example.com", PasswordHash:hash, Roles:[]string{"admin"}}}, sessions, audit, time.Hour, true, func() time.Time { return now })
	if err != nil { t.Fatal(err) }
	result, err := service.Login(" ADMIN@example.com ", "correct horse battery staple")
	if err != nil { t.Fatal(err) }
	if result.User.ID != "user-1" || result.Credentials.Token == "" || result.Credentials.CSRFToken == "" { t.Fatal("expected user and opaque credentials") }
	if len(sessions.values) != 1 || len(audit.events) != 1 || audit.events[0].Action != "identity.login_succeeded" { t.Fatal("expected persisted session and audit event") }
	session, err := service.ResolveSession(result.Credentials.Token)
	if err != nil || session.UserID != "user-1" { t.Fatalf("session resolution failed: %v", err) }
	if !VerifyCSRF(session.CSRFHash, result.Credentials.CSRFToken) || VerifyCSRF(session.CSRFHash, "invalid") { t.Fatal("CSRF token verification failed") }
}

func TestLoginDoesNotRevealUnknownUserOrBadPassword(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil { t.Fatal(err) }
	sessions := &testSessions{values: map[[32]byte]Session{}}
	audit := &testAudit{}
	service, err := NewAuthService(testUsers{user: User{ID:"user-1", Email:"admin@example.com", PasswordHash:hash}}, sessions, audit, time.Hour, true, time.Now)
	if err != nil { t.Fatal(err) }
	if _, err := service.Login("missing@example.com", "correct horse battery staple"); !errors.Is(err, ErrInvalidCredentials) { t.Fatalf("unexpected error: %v", err) }
	if _, err := service.Login("admin@example.com", "incorrect password here"); !errors.Is(err, ErrInvalidCredentials) { t.Fatalf("unexpected error: %v", err) }
	if len(sessions.values) != 0 { t.Fatal("failed login must not create a session") }
}

func TestLoginRollsBackSessionWhenAuditFails(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil { t.Fatal(err) }
	sessions := &testSessions{values: map[[32]byte]Session{}}
	audit := &testAudit{err: errors.New("audit unavailable")}
	service, err := NewAuthService(testUsers{user: User{ID:"user-1", Email:"admin@example.com", PasswordHash:hash}}, sessions, audit, time.Hour, true, time.Now)
	if err != nil { t.Fatal(err) }
	if _, err := service.Login("admin@example.com", "correct horse battery staple"); err == nil { t.Fatal("expected audit failure to abort login") }
	if len(sessions.values) != 0 { t.Fatal("session must be removed when audit fails") }
}

func TestResolveSessionRejectsExpiredSession(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	sessions := &testSessions{values: map[[32]byte]Session{}}
	session, credentials, err := NewSession("user-1", now.Add(-2*time.Hour), time.Hour)
	if err != nil { t.Fatal(err) }
	sessions.values[session.TokenHash] = session
	service, err := NewAuthService(testUsers{}, sessions, &testAudit{}, time.Hour, true, func() time.Time { return now })
	if err != nil { t.Fatal(err) }
	if _, err := service.ResolveSession(credentials.Token); !errors.Is(err, ErrSessionNotFound) { t.Fatalf("expected expired session rejection, got %v", err) }
}
