package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/dawoodalbarakani/momken-forge/internal/authorization"
	"github.com/dawoodalbarakani/momken-forge/internal/identity"
)

type ReadinessCheck func(context.Context) error

type Server struct {
	logger *slog.Logger
	checks []ReadinessCheck
	auth *identity.AuthService
	loginLimiter *LoginLimiter
	policy authorization.PolicyLoader
	security roleAdministrationStore
}

func New(logger *slog.Logger, checks ...ReadinessCheck) *Server {
	return newServer(logger, nil, nil, checks...)
}

func NewWithAuth(logger *slog.Logger, auth *identity.AuthService, checks ...ReadinessCheck) *Server {
	return newServer(logger, auth, NewLoginLimiter(10, time.Minute, nil), checks...)
}

func NewWithAuthAndLimiter(logger *slog.Logger, auth *identity.AuthService, limiter *LoginLimiter, checks ...ReadinessCheck) *Server {
	if limiter == nil { limiter = NewLoginLimiter(10, time.Minute, nil) }
	return newServer(logger, auth, limiter, checks...)
}

// NewWithAuthorization configures server-side policy loading for protected module routes.
func NewWithAuthorization(logger *slog.Logger, auth *identity.AuthService, limiter *LoginLimiter, policy authorization.PolicyLoader, checks ...ReadinessCheck) *Server {
	if limiter == nil { limiter = NewLoginLimiter(10, time.Minute, nil) }
	server := newServer(logger, auth, limiter, checks...)
	server.policy = policy
	if security, ok := policy.(roleAdministrationStore); ok { server.security = security }
	return server
}

// Protect composes session authentication with deny-by-default permission evaluation.
// Resource identity must be resolved from trusted server-side data, never request input alone.
func (s *Server) Protect(action string, resource authorization.ResourceResolver, next http.Handler) http.Handler {
	return s.authenticationMiddleware(authorization.Require(s.policy, PrincipalFromRequest, resource, action, next))
}

func newServer(logger *slog.Logger, auth *identity.AuthService, limiter *LoginLimiter, checks ...ReadinessCheck) *Server {
	if logger == nil { logger = slog.Default() }
	return &Server{logger: logger, checks: checks, auth: auth, loginLimiter: limiter}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", s.live)
	mux.HandleFunc("GET /health/ready", s.ready)
	mux.Handle("POST /api/v1/auth/login", s.sameOriginGuard(http.HandlerFunc(s.login)))
	mux.Handle("GET /api/v1/auth/session", s.authenticationMiddleware(http.HandlerFunc(s.session)))
	mux.Handle("POST /api/v1/auth/logout", s.sameOriginGuard(http.HandlerFunc(s.logout)))
	mux.Handle("POST /api/v1/auth/password", s.sameOriginGuard(http.HandlerFunc(s.changePassword)))
	s.registerSecurityRoutes(mux)
	mux.HandleFunc("/", s.notFound)
	return s.securityHeaders(s.requestID(mux))
}

func (s *Server) live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	for _, check := range s.checks {
		if err := check(r.Context()); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "resource not found", w.Header().Get("X-Request-ID"))
}

func (s *Server) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := validRequestID(r.Header.Get("X-Request-ID"))
		if id == "" { id = newRequestID() }
		w.Header().Set("X-Request-ID", id)
		start := time.Now()
		next.ServeHTTP(w, r)
		s.logger.InfoContext(r.Context(), "http_request", "request_id", id, "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(start).Milliseconds())
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'")
		next.ServeHTTP(w, r)
	})
}

func validRequestID(value string) string {
	id := strings.TrimSpace(value)
	if len(id) == 0 || len(id) > 128 { return "" }
	for _, r := range id { if r < 0x21 || r > 0x7e { return "" } }
	return id
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil { return "unavailable" }
	return hex.EncodeToString(b[:])
}

func writeError(w http.ResponseWriter, status int, code, message, requestID string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message, "request_id": requestID}})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
