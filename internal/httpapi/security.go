package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/dawoodalbarakani/momken-forge/internal/authorization"
	"github.com/dawoodalbarakani/momken-forge/internal/identity"
)

type roleAdministrationStore interface {
	ListRoles(context.Context) ([]identity.RoleSummary, error)
	ListPermissions(context.Context) ([]identity.PermissionSummary, error)
	ListRolePermissions(context.Context, string) ([]string, error)
	ReplaceRolePermissions(context.Context, string, []string, string) error
}

type replaceRolePermissionsRequest struct {
	Permissions []string `json:"permissions"`
}

var securityCatalogResource = authorization.Resource{Type: "security", ID: "permission-catalog"}

func (s *Server) registerSecurityRoutes(mux *http.ServeMux) {
	if s.security == nil { return }
	mux.Handle("GET /api/v1/security/roles", s.Protect("permissions.read", fixedSecurityResource, http.HandlerFunc(s.listRoles)))
	mux.Handle("GET /api/v1/security/permissions", s.Protect("permissions.read", fixedSecurityResource, http.HandlerFunc(s.listPermissions)))
	mux.Handle("GET /api/v1/security/roles/{role}/permissions", s.Protect("permissions.read", fixedSecurityResource, http.HandlerFunc(s.listRolePermissions)))
	mux.Handle("PUT /api/v1/security/roles/{role}/permissions", s.sameOriginGuard(s.Protect("permissions.manage", fixedSecurityResource, http.HandlerFunc(s.replaceRolePermissions))))
}

func fixedSecurityResource(*http.Request) (authorization.Resource, error) {
	return securityCatalogResource, nil
}

func (s *Server) listRoles(w http.ResponseWriter, r *http.Request) {
	items, err := s.security.ListRoles(r.Context())
	if err != nil { writeError(w, http.StatusServiceUnavailable, "security_store_unavailable", "unable to load roles", w.Header().Get("X-Request-ID")); return }
	writeJSON(w, http.StatusOK, map[string]any{"roles": items})
}

func (s *Server) listPermissions(w http.ResponseWriter, r *http.Request) {
	items, err := s.security.ListPermissions(r.Context())
	if err != nil { writeError(w, http.StatusServiceUnavailable, "security_store_unavailable", "unable to load permissions", w.Header().Get("X-Request-ID")); return }
	writeJSON(w, http.StatusOK, map[string]any{"permissions": items})
}

func (s *Server) listRolePermissions(w http.ResponseWriter, r *http.Request) {
	items, err := s.security.ListRolePermissions(r.Context(), r.PathValue("role"))
	if errors.Is(err, identity.ErrRoleNotFound) { writeError(w, http.StatusNotFound, "role_not_found", "role not found", w.Header().Get("X-Request-ID")); return }
	if err != nil { writeError(w, http.StatusServiceUnavailable, "security_store_unavailable", "unable to load role permissions", w.Header().Get("X-Request-ID")); return }
	writeJSON(w, http.StatusOK, map[string]any{"role": r.PathValue("role"), "permissions": items})
}

func (s *Server) replaceRolePermissions(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.sessionWithCSRF(w, r); !ok { return }
	var input replaceRolePermissionsRequest
	if err := decodeJSON(w, r, &input); err != nil || input.Permissions == nil || len(input.Permissions) > 256 {
		writeError(w, http.StatusBadRequest, "invalid_request", "permissions must be an array containing at most 256 names", w.Header().Get("X-Request-ID"))
		return
	}
	principal, ok := PrincipalFromRequest(r)
	if !ok || principal.UserID == "" { writeError(w, http.StatusUnauthorized, "unauthenticated", "authentication required", w.Header().Get("X-Request-ID")); return }
	if err := s.security.ReplaceRolePermissions(r.Context(), r.PathValue("role"), input.Permissions, principal.UserID); err != nil {
		switch {
		case errors.Is(err, identity.ErrRoleNotFound):
			writeError(w, http.StatusNotFound, "role_not_found", "role not found", w.Header().Get("X-Request-ID"))
		case errors.Is(err, identity.ErrPermissionNotFound), errors.Is(err, identity.ErrImmutableRole), errors.Is(err, identity.ErrPermissionDelegation):
			writeError(w, http.StatusBadRequest, "invalid_permission_change", "requested role permission change is not allowed", w.Header().Get("X-Request-ID"))
		default:
			s.logger.ErrorContext(r.Context(), "role_permission_update_failed", "error", err)
			writeError(w, http.StatusInternalServerError, "security_update_failed", "unable to update role permissions", w.Header().Get("X-Request-ID"))
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"role": r.PathValue("role"), "permissions": input.Permissions, "status": "updated"})
}
