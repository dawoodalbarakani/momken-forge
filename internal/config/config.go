package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment     string
	HTTPAddr        string
	ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		Environment:     env("MOMKEN_ENV", "development"),
		HTTPAddr:        env("MOMKEN_HTTP_ADDR", ":8080"),
		ShutdownTimeout: 10 * time.Second,
	}
	raw := strings.TrimSpace(os.Getenv("MOMKEN_SHUTDOWN_TIMEOUT"))
	if raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil { return Config{}, fmt.Errorf("MOMKEN_SHUTDOWN_TIMEOUT: %w", err) }
		cfg.ShutdownTimeout = d
	}
	if raw := strings.TrimSpace(os.Getenv("MOMKEN_HTTP_PORT")); raw != "" {
		port, err := strconv.Atoi(raw)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("MOMKEN_HTTP_PORT must be an integer between 1 and 65535")
		}
		cfg.HTTPAddr = net.JoinHostPort("", strconv.Itoa(port))
	}
	if err := cfg.Validate(); err != nil { return Config{}, err }
	return cfg, nil
}

func (c Config) Validate() error {
	switch c.Environment {
	case "development", "test", "staging", "production":
	default:
		return fmt.Errorf("MOMKEN_ENV must be development, test, staging, or production")
	}
	if strings.TrimSpace(c.HTTPAddr) == "" { return fmt.Errorf("HTTP address must not be empty") }
	_, portText, err := net.SplitHostPort(c.HTTPAddr)
	if err != nil { return fmt.Errorf("HTTP address must be host:port: %w", err) }
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("HTTP address port must be an integer between 1 and 65535")
	}
	if c.ShutdownTimeout <= 0 { return fmt.Errorf("shutdown timeout must be positive") }
	return nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" { return value }
	return fallback
}
