package config

import (
	"testing"
	"time"
)

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name string
		cfg Config
		wantErr bool
	}{
		{"valid", Config{Environment:"test", HTTPAddr:":8080", ShutdownTimeout:time.Second}, false},
		{"valid ipv6", Config{Environment:"test", HTTPAddr:"[::1]:8080", ShutdownTimeout:time.Second}, false},
		{"unknown environment", Config{Environment:"qa", HTTPAddr:":8080", ShutdownTimeout:time.Second}, true},
		{"empty address", Config{Environment:"test", ShutdownTimeout:time.Second}, true},
		{"invalid address", Config{Environment:"test", HTTPAddr:"localhost", ShutdownTimeout:time.Second}, true},
		{"invalid port", Config{Environment:"test", HTTPAddr:":abc", ShutdownTimeout:time.Second}, true},
		{"out of range port", Config{Environment:"test", HTTPAddr:":70000", ShutdownTimeout:time.Second}, true},
		{"non-positive timeout", Config{Environment:"test", HTTPAddr:":8080"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr { t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr) }
		})
	}
}

func TestLoadDefaults(t *testing.T) {
	for _, key := range []string{"MOMKEN_ENV","MOMKEN_HTTP_ADDR","MOMKEN_HTTP_PORT","MOMKEN_SHUTDOWN_TIMEOUT"} { t.Setenv(key, "") }
	cfg, err := Load()
	if err != nil { t.Fatal(err) }
	if cfg.Environment != "development" || cfg.HTTPAddr != ":8080" || cfg.ShutdownTimeout != 10*time.Second { t.Fatalf("unexpected defaults: %+v", cfg) }
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	t.Setenv("MOMKEN_HTTP_PORT", "70000")
	if _, err := Load(); err == nil { t.Fatal("expected invalid port error") }
}

func TestLoadRejectsInvalidShutdownTimeout(t *testing.T) {
	t.Setenv("MOMKEN_SHUTDOWN_TIMEOUT", "soon")
	if _, err := Load(); err == nil { t.Fatal("expected invalid shutdown timeout error") }
}
