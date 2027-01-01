package authorization

import (
	"context"
	"encoding/json"
	"net/http"
)

type PolicyLoader interface {
	LoadAuthorizationPolicy(context.Context) (Policy, error)
}

type PrincipalResolver func(*http.Request) (Principal, bool)
type ResourceResolver func(*http.Request) (Resource, error)

// Require evaluates the current persisted policy for each request. It deliberately
// fails closed on missing identity, resource lookup errors, and policy-store errors.
func Require(loader PolicyLoader, principal PrincipalResolver, resource ResourceResolver, action string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if loader == nil || principal == nil || resource == nil || next == nil || action == "" {
			writeAuthorizationError(w, http.StatusServiceUnavailable, "authorization_unavailable")
			return
		}
		identity, ok := principal(r)
		if !ok || identity.UserID == "" {
			writeAuthorizationError(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		target, err := resource(r)
		if err != nil || target.Type == "" || target.ID == "" {
			writeAuthorizationError(w, http.StatusNotFound, "resource_not_found")
			return
		}
		policy, err := loader.LoadAuthorizationPolicy(r.Context())
		if err != nil {
			writeAuthorizationError(w, http.StatusServiceUnavailable, "authorization_unavailable")
			return
		}
		if !policy.Allows(identity, action, target) {
			writeAuthorizationError(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeAuthorizationError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{"code": code, "message": "request is not authorized"},
	})
}
