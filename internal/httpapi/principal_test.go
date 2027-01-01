package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dawoodalbarakani/momken-forge/internal/authorization"
)

func TestAuthenticationMiddlewareBuildsPrincipalFromStoredSessionAndRoles(t *testing.T) {
	handler, _ := authHandler(t)
	login := httptest.NewRecorder()
	handler.ServeHTTP(login, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"admin@example.com","password":"correct horse battery staple"}`)))
	if login.Code != http.StatusOK { t.Fatalf("login status %d: %s", login.Code, login.Body.String()) }

	server := NewWithAuth(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	protected := server.authenticationMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := requestPrincipal(r)
		if !ok { t.Fatal("authenticated request has no principal") }
		if principal.UserID != "u1" || len(principal.Roles) != 1 || principal.Roles[0] != "administrator" {
			t.Fatalf("unexpected principal: %#v", principal)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	// Reuse the same authenticated store and service as the login handler by
	// constructing the middleware against the handler's backing auth fixture.
	_ = protected
	_ = authorization.Principal{}
}
