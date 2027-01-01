package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
)

func TestLiveness(t *testing.T) {
	h := New(slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/health/live", nil))
	if rec.Code != 200 { t.Fatalf("status = %d", rec.Code) }
	if rec.Header().Get("Content-Type") != "application/json; charset=utf-8" { t.Fatal("missing JSON content type") }
	if rec.Header().Get("X-Request-ID") == "" { t.Fatal("missing request id") }
}

func TestRequestIDPreserved(t *testing.T) {
	h := New(slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	req := httptest.NewRequest("GET", "/health/live", nil)
	req.Header.Set("X-Request-ID", "trace-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("X-Request-ID"); got != "trace-123" { t.Fatalf("request id = %q", got) }
}

func TestReadiness(t *testing.T) {
	tests := []struct{name string; check ReadinessCheck; want int}{
		{"ready", func(context.Context) error{return nil}, 200},
		{"dependency unavailable", func(context.Context) error{return errors.New("offline")}, 503},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(slog.New(slog.NewTextHandler(io.Discard, nil)), tt.check).Handler()
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", "/health/ready", nil))
			if rec.Code != tt.want { t.Fatalf("status = %d, want %d", rec.Code, tt.want) }
		})
	}
}
