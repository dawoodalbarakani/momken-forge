package authorization

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testPolicyLoader struct {
	policy Policy
	err error
}

func (l testPolicyLoader) LoadAuthorizationPolicy(context.Context) (Policy, error) {
	return l.policy, l.err
}

func TestRequireAllowsExplicitPermission(t *testing.T) {
	loader := testPolicyLoader{policy: Policy{RolePermissions: map[string]map[string]bool{"reader": {"document:read:any": true}}}}
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { called = true; w.WriteHeader(http.StatusNoContent) })
	handler := Require(loader,
		func(*http.Request) (Principal, bool) { return Principal{UserID: "u1", Roles: []string{"reader"}}, true },
		func(*http.Request) (Resource, error) { return Resource{Type: "document", ID: "d1", Owner: "u2"}, nil },
		"document:read:any", next)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/documents/d1", nil))
	if rec.Code != http.StatusNoContent || !called { t.Fatalf("status=%d called=%v", rec.Code, called) }
}

func TestRequireDeniesCrossUserObjectWithoutPermission(t *testing.T) {
	loader := testPolicyLoader{policy: Policy{OwnerPermissions: map[string]bool{"document:read:own": true}}}
	called := false
	handler := Require(loader,
		func(*http.Request) (Principal, bool) { return Principal{UserID: "u1"}, true },
		func(*http.Request) (Resource, error) { return Resource{Type: "document", ID: "d1", Owner: "u2"}, nil },
		"document:read:own", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/documents/d1", nil))
	if rec.Code != http.StatusForbidden || called { t.Fatalf("status=%d called=%v", rec.Code, called) }
}

func TestRequireFailsClosedOnPolicyStoreFailure(t *testing.T) {
	handler := Require(testPolicyLoader{err: errors.New("database unavailable")},
		func(*http.Request) (Principal, bool) { return Principal{UserID: "u1"}, true },
		func(*http.Request) (Resource, error) { return Resource{Type: "document", ID: "d1"}, nil },
		"document:read:any", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("handler must not run") }))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/documents/d1", nil))
	if rec.Code != http.StatusServiceUnavailable { t.Fatalf("status=%d", rec.Code) }
}

func TestRequireRejectsUnauthenticatedAndMissingResource(t *testing.T) {
	loader := testPolicyLoader{}
	principal := func(*http.Request) (Principal, bool) { return Principal{}, false }
	resource := func(*http.Request) (Resource, error) { return Resource{}, nil }
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("handler must not run") })
	rec := httptest.NewRecorder()
	Require(loader, principal, resource, "document:read:any", next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusUnauthorized { t.Fatalf("unauthenticated status=%d", rec.Code) }

	principal = func(*http.Request) (Principal, bool) { return Principal{UserID: "u1"}, true }
	rec = httptest.NewRecorder()
	Require(loader, principal, resource, "document:read:any", next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNotFound { t.Fatalf("missing resource status=%d", rec.Code) }
}
