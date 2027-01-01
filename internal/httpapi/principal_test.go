package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dawoodalbarakani/momken-forge/internal/authorization"
	"github.com/dawoodalbarakani/momken-forge/internal/identity"
)

func TestAuthenticationMiddlewareBuildsPrincipalFromStoredSessionAndRoles(t *testing.T) {
	_, store := authHandler(t)
	service, err := identity.NewAuthService(store, store, store, time.Hour, true, time.Now)
	if err != nil { t.Fatal(err) }
	server := NewWithAuth(slog.New(slog.NewTextHandler(io.Discard, nil)), service)
	handler := server.Handler()

	login := httptest.NewRecorder()
	handler.ServeHTTP(login, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"admin@example.com","password":"correct horse battery staple"}`)))
	if login.Code != http.StatusOK { t.Fatalf("login status %d: %s", login.Code, login.Body.String()) }

	protected := server.authenticationMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := PrincipalFromRequest(r)
		if !ok { t.Fatal("authenticated request has no principal") }
		if principal.UserID != "u1" || len(principal.Roles) != 1 || principal.Roles[0] != "administrator" {
			t.Fatalf("unexpected principal: %#v", principal)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	for _, cookie := range login.Result().Cookies() { req.AddCookie(cookie) }
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, req)
	if response.Code != http.StatusNoContent { t.Fatalf("protected status %d: %s", response.Code, response.Body.String()) }
}

func TestAuthenticationMiddlewareRejectsMissingAndRevokedSessions(t *testing.T) {
	_, store := authHandler(t)
	service, err := identity.NewAuthService(store, store, store, time.Hour, true, time.Now)
	if err != nil { t.Fatal(err) }
	server := NewWithAuth(slog.New(slog.NewTextHandler(io.Discard, nil)), service)
	protected := server.authenticationMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))

	missing := httptest.NewRecorder()
	protected.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/protected", nil))
	if missing.Code != http.StatusUnauthorized { t.Fatalf("missing session status %d", missing.Code) }

	login := httptest.NewRecorder()
	server.Handler().ServeHTTP(login, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"admin@example.com","password":"correct horse battery staple"}`)))
	var token string
	for _, cookie := range login.Result().Cookies() { if cookie.Name == "momken_session" { token = cookie.Value } }
	if token == "" { t.Fatal("login did not issue session token") }
	if err := service.Logout(t.Context(), token); err != nil { t.Fatal(err) }

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "momken_session", Value: token})
	revoked := httptest.NewRecorder()
	protected.ServeHTTP(revoked, req)
	if revoked.Code != http.StatusUnauthorized { t.Fatalf("revoked session status %d", revoked.Code) }
}

type unavailableSessionRepository struct { *authStore }
func (unavailableSessionRepository) FindSession(context.Context, [32]byte) (identity.Session, error) {
	return identity.Session{}, errors.New("database unavailable")
}

func TestAuthenticationMiddlewareFailsClosedWhenSessionStoreUnavailable(t *testing.T) {
	_, store := authHandler(t)
	service, err := identity.NewAuthService(store, unavailableSessionRepository{authStore:store}, store, time.Hour, true, time.Now)
	if err != nil { t.Fatal(err) }
	server := NewWithAuth(slog.New(slog.NewTextHandler(io.Discard, nil)), service)
	protected := server.authenticationMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name:"momken_session", Value:"synthetic-token"})
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, req)
	if response.Code != http.StatusServiceUnavailable { t.Fatalf("store failure status %d: %s", response.Code, response.Body.String()) }
}

func TestAuthenticationMiddlewareRejectsDisabledUser(t *testing.T) {
	_, store := authHandler(t)
	session, credentials, err := identity.NewSession(store.user.ID, time.Now(), time.Hour)
	if err != nil { t.Fatal(err) }
	if err := store.CreateSession(t.Context(), session); err != nil { t.Fatal(err) }
	store.user.Disabled = true
	service, err := identity.NewAuthService(store, store, store, time.Hour, true, time.Now)
	if err != nil { t.Fatal(err) }
	server := NewWithAuth(slog.New(slog.NewTextHandler(io.Discard, nil)), service)
	protected := server.authenticationMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name:"momken_session", Value:credentials.Token})
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, req)
	if response.Code != http.StatusUnauthorized { t.Fatalf("disabled user status %d", response.Code) }
}


type principalTestPolicyLoader struct { policy authorization.Policy; err error }
func (l principalTestPolicyLoader) LoadAuthorizationPolicy(context.Context) (authorization.Policy, error) { return l.policy, l.err }

func TestProtectComposesSessionAndPermissionChecks(t *testing.T) {
	_, store := authHandler(t)
	service, err := identity.NewAuthService(store, store, store, time.Hour, true, time.Now)
	if err != nil { t.Fatal(err) }
	policy := principalTestPolicyLoader{policy: authorization.Policy{
		RolePermissions: map[string]map[string]bool{"administrator": {"record:read:any": true}},
		OwnerPermissions: map[string]bool{"record:read:own": true},
	}}
	server := NewWithAuthorization(slog.New(slog.NewTextHandler(io.Discard, nil)), service, nil, policy)
	login := httptest.NewRecorder()
	server.Handler().ServeHTTP(login, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"admin@example.com","password":"correct horse battery staple"}`)))
	if login.Code != http.StatusOK { t.Fatalf("login status %d: %s", login.Code, login.Body.String()) }

	resource := func(*http.Request) (authorization.Resource, error) {
		return authorization.Resource{Type:"record", ID:"r-1", Owner:"u2"}, nil
	}
	protected := server.Protect("record:read:any", resource, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/records/r-1", nil)
	for _, cookie := range login.Result().Cookies() { req.AddCookie(cookie) }
	req.Header.Set("X-User-ID", "u2")
	req.Header.Set("X-Roles", "superadmin")
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, req)
	if response.Code != http.StatusNoContent { t.Fatalf("authorized status %d: %s", response.Code, response.Body.String()) }

	ownerOnly := server.Protect("record:read:own", resource, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("cross-user resource must not reach handler")
	}))
	response = httptest.NewRecorder()
	ownerOnly.ServeHTTP(response, req)
	if response.Code != http.StatusForbidden { t.Fatalf("cross-user status %d: %s", response.Code, response.Body.String()) }
}

func TestProtectFailsClosedWithoutPolicyLoader(t *testing.T) {
	_, store := authHandler(t)
	service, err := identity.NewAuthService(store, store, store, time.Hour, true, time.Now)
	if err != nil { t.Fatal(err) }
	server := NewWithAuth(slog.New(slog.NewTextHandler(io.Discard, nil)), service)
	login := httptest.NewRecorder()
	server.Handler().ServeHTTP(login, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"admin@example.com","password":"correct horse battery staple"}`)))
	req := httptest.NewRequest(http.MethodGet, "/records/r-1", nil)
	for _, cookie := range login.Result().Cookies() { req.AddCookie(cookie) }
	handler := server.Protect("record:read:any", func(*http.Request) (authorization.Resource, error) {
		return authorization.Resource{Type:"record", ID:"r-1"}, nil
	}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("handler must not run") }))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != http.StatusServiceUnavailable { t.Fatalf("status %d: %s", response.Code, response.Body.String()) }
}
