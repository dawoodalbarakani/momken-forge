package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/dawoodalbarakani/momken-forge/internal/authorization"
	"github.com/dawoodalbarakani/momken-forge/internal/identity"
)

type principalContextKey struct{}

type authenticatedUser struct {
	user identity.User
	principal authorization.Principal
}

func authenticatedUserFromContext(ctx context.Context) (authenticatedUser, bool) {
	value, ok := ctx.Value(principalContextKey{}).(authenticatedUser)
	return value, ok
}

// PrincipalFromRequest returns only the server-validated principal installed by
// authenticationMiddleware. Client-supplied identity and role headers are ignored.
// It is intended for trusted server-side module resource resolvers and handlers.
func PrincipalFromRequest(r *http.Request) (authorization.Principal, bool) {
	value, ok := authenticatedUserFromContext(r.Context())
	return value.principal, ok
}

func (s *Server) authenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.auth == nil {
			writeError(w, http.StatusServiceUnavailable, "auth_unavailable", "authentication is not configured", w.Header().Get("X-Request-ID"))
			return
		}
		token, err := identity.SessionFromRequest(r)
		if err != nil {
			identity.ClearSessionCookie(w, s.auth.SecureCookies())
			writeError(w, http.StatusUnauthorized, "unauthenticated", "authentication required", w.Header().Get("X-Request-ID"))
			return
		}
		session, err := s.auth.ResolveSession(r.Context(), token)
		if err != nil {
			identity.ClearSessionCookie(w, s.auth.SecureCookies())
			if errors.Is(err, identity.ErrSessionNotFound) {
				writeError(w, http.StatusUnauthorized, "unauthenticated", "authentication required", w.Header().Get("X-Request-ID"))
			} else {
				s.logger.ErrorContext(r.Context(), "authentication_session_lookup_failed", "error", err)
				writeError(w, http.StatusServiceUnavailable, "auth_unavailable", "authentication is temporarily unavailable", w.Header().Get("X-Request-ID"))
			}
			return
		}
		user, err := s.auth.UserByID(r.Context(), session.UserID)
		if err != nil || user.Disabled {
			identity.ClearSessionCookie(w, s.auth.SecureCookies())
			if err != nil && !errors.Is(err, identity.ErrUserNotFound) {
				s.logger.ErrorContext(r.Context(), "authentication_user_lookup_failed", "error", err)
				writeError(w, http.StatusServiceUnavailable, "auth_unavailable", "authentication is temporarily unavailable", w.Header().Get("X-Request-ID"))
				return
			}
			writeError(w, http.StatusUnauthorized, "unauthenticated", "authentication required", w.Header().Get("X-Request-ID"))
			return
		}
		value := authenticatedUser{
			user: user,
			principal: authorization.Principal{UserID: user.ID, Roles: append([]string(nil), user.Roles...)},
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), principalContextKey{}, value)))
	})
}
