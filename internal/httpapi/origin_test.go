package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMutationRejectsCrossOriginLogin(t *testing.T) {
	h, _ := authHandler(t)
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"email":"user@example.com","password":"wrong"}`))
	req.Header.Set("Origin", "https://attacker.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), "origin_rejected") {
		t.Fatalf("expected origin rejection, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestMutationAllowsMatchingOrigin(t *testing.T) {
	h, _ := authHandler(t)
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader("not-json"))
	req.Header.Set("Origin", "http://example.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("matching origin should reach handler, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestMutationRejectsMalformedAndOpaqueOrigins(t *testing.T) {
	for _, origin := range []string{"null", "https://user@localhost", "http://localhost/path", "http://localhost?x=1", "ftp://localhost"} {
		t.Run(origin, func(t *testing.T) {
			h, _ := authHandler(t)
			req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader("{}"))
			req.Header.Set("Origin", origin)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != 403 {
				t.Fatalf("expected 403 for Origin %q, got %d", origin, rec.Code)
			}
		})
	}
}

func TestMutationAllowsOriginlessNonBrowserClient(t *testing.T) {
	h, _ := authHandler(t)
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader("not-json"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("originless request should reach JSON validation, got %d", rec.Code)
	}
}
