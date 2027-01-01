package httpapi

import (
	"net/http"
	"net/url"
	"strings"
)

// sameOriginGuard rejects browser-supplied cross-origin mutations. Requests
// without Origin remain available to non-browser clients; cookie-authenticated
// mutations still require the independent double-submit CSRF token.
func (s *Server) sameOriginGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimSpace(r.Header.Get("Origin"))
		if raw != "" {
			u, err := url.Parse(raw)
			if err != nil || u.Opaque != "" || u.User != nil || u.Host == "" ||
				(u.Scheme != "http" && u.Scheme != "https") ||
				(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" ||
				!strings.EqualFold(u.Host, r.Host) {
				writeError(w, http.StatusForbidden, "origin_rejected", "request origin is not allowed", w.Header().Get("X-Request-ID"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
