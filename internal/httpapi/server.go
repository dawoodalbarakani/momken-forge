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
)

type ReadinessCheck func(context.Context) error

type Server struct {
	logger *slog.Logger
	checks []ReadinessCheck
}

func New(logger *slog.Logger, checks ...ReadinessCheck) *Server {
	if logger == nil { logger = slog.Default() }
	return &Server{logger: logger, checks: checks}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", s.live)
	mux.HandleFunc("GET /health/ready", s.ready)
	mux.HandleFunc("/", s.notFound)
	return s.requestID(mux)
}

func (s *Server) live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status":"ok"})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	for _, check := range s.checks {
		if err := check(r.Context()); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status":"not_ready"})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status":"ready"})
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
		s.logger.InfoContext(r.Context(), "http_request",
			"request_id", id, "method", r.Method, "path", r.URL.Path,
			"duration_ms", time.Since(start).Milliseconds())
	})
}

func validRequestID(value string) string {
	id := strings.TrimSpace(value)
	if len(id) == 0 || len(id) > 128 { return "" }
	for _, r := range id {
		if r < 0x21 || r > 0x7e { return "" }
	}
	return id
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil { return "unavailable" }
	return hex.EncodeToString(b[:])
}

func writeError(w http.ResponseWriter, status int, code, message, requestID string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code": code, "message": message, "request_id": requestID,
		},
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
