package httpapi

import (
	"context"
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

type securityAPIStore struct { *authStore; grants []string }
func (s *securityAPIStore) LoadAuthorizationPolicy(context.Context) (authorization.Policy, error) {
	return authorization.Policy{RolePermissions: map[string]map[string]bool{
		"administrator": {"permissions.read": true, "permissions.manage": true},
		"business_user": {"permissions.read": true},
	}}, nil
}
func (s *securityAPIStore) ListRoles(context.Context) ([]identity.RoleSummary, error) {
	return []identity.RoleSummary{{Name:"administrator"}, {Name:"builder"}}, nil
}
func (s *securityAPIStore) ListPermissions(context.Context) ([]identity.PermissionSummary, error) {
	return []identity.PermissionSummary{{Name:"metadata.read"}, {Name:"reports.run"}}, nil
}
func (s *securityAPIStore) ListRolePermissions(_ context.Context, role string) ([]string, error) {
	if role != "builder" { return nil, identity.ErrRoleNotFound }
	return append([]string(nil), s.grants...), nil
}
func (s *securityAPIStore) ReplaceRolePermissions(_ context.Context, role string, permissions []string, actor string) error {
	if role != "builder" { return identity.ErrRoleNotFound }
	if actor != s.user.ID { return identity.ErrUserNotFound }
	s.grants = append([]string(nil), permissions...)
	return nil
}

func securityAPIHandler(t *testing.T) (http.Handler, *securityAPIStore) {
	t.Helper()
	hash, err := identity.HashPassword("correct horse battery staple")
	if err != nil { t.Fatal(err) }
	base := &authStore{user: identity.User{ID:"security-admin", Email:"security@example.test", PasswordHash:hash, Roles:[]string{"administrator"}}, sessions:map[[32]byte]identity.Session{}}
	store := &securityAPIStore{authStore:base, grants:[]string{"metadata.read"}}
	auth, err := identity.NewAuthService(store, store, store, time.Hour, true, time.Now)
	if err != nil { t.Fatal(err) }
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewWithAuthorization(logger, auth, nil, store).Handler(), store
}

func securityLoginCookies(t *testing.T, handler http.Handler) []*http.Cookie {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"security@example.test","password":"correct horse battery staple"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK { t.Fatalf("login status %d: %s", rec.Code, rec.Body.String()) }
	return rec.Result().Cookies()
}

func TestSecurityRoleCatalogRequiresAuthenticatedPermission(t *testing.T) {
	handler, _ := securityAPIHandler(t)
	unauthenticated := httptest.NewRecorder()
	handler.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/api/v1/security/roles", nil))
	if unauthenticated.Code != http.StatusUnauthorized { t.Fatalf("unauthenticated status %d", unauthenticated.Code) }

	req := httptest.NewRequest(http.MethodGet, "/api/v1/security/roles", nil)
	for _, cookie := range securityLoginCookies(t, handler) { req.AddCookie(cookie) }
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "administrator") { t.Fatalf("roles response %d: %s", rec.Code, rec.Body.String()) }
}

func TestSecurityRolePermissionUpdateRequiresCSRFAndAuditedStoreOperation(t *testing.T) {
	handler, store := securityAPIHandler(t)
	cookies := securityLoginCookies(t, handler)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/security/roles/builder/permissions", strings.NewReader(`{"permissions":["reports.run"]}`))
	for _, cookie := range cookies { req.AddCookie(cookie) }
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden { t.Fatalf("missing CSRF status %d: %s", rec.Code, rec.Body.String()) }
	if len(store.grants) != 1 || store.grants[0] != "metadata.read" { t.Fatal("CSRF failure changed role grants") }

	req = httptest.NewRequest(http.MethodPut, "/api/v1/security/roles/builder/permissions", strings.NewReader(`{"permissions":["reports.run"]}`))
	for _, cookie := range cookies {
		req.AddCookie(cookie)
		if cookie.Name == "momken_csrf" { req.Header.Set("X-CSRF-Token", cookie.Value) }
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK { t.Fatalf("update status %d: %s", rec.Code, rec.Body.String()) }
	if len(store.grants) != 1 || store.grants[0] != "reports.run" { t.Fatalf("grants not updated: %#v", store.grants) }
}

func TestSecurityRolePermissionUpdateIsForbiddenWithoutManagePermission(t *testing.T) {
	handler, store := securityAPIHandler(t)
	store.user.Roles = []string{"business_user"}
	cookies := securityLoginCookies(t, handler)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/security/roles/builder/permissions", strings.NewReader(`{"permissions":["reports.run"]}`))
	for _, cookie := range cookies {
		req.AddCookie(cookie)
		if cookie.Name == "momken_csrf" { req.Header.Set("X-CSRF-Token", cookie.Value) }
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden { t.Fatalf("expected forbidden, got %d: %s", rec.Code, rec.Body.String()) }
	if len(store.grants) != 1 || store.grants[0] != "metadata.read" { t.Fatal("unauthorized user changed role grants") }
}
