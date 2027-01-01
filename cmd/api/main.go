package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/dawoodalbarakani/momken-forge/internal/config"
	"github.com/dawoodalbarakani/momken-forge/internal/httpapi"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("api_stopped_with_error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil { return err }
	ctx, stop := signalContext()
	defer stop()

	srv := &http.Server{Addr:cfg.HTTPAddr, Handler:httpapi.New(logger).Handler(),
		ReadHeaderTimeout:5*time.Second, IdleTimeout:60*time.Second}
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("api_listening", "address", cfg.HTTPAddr, "environment", cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			stop()
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}
		select {
		case serveErr := <-serverErr:
			return serveErr
		default:
			return nil
		}
	}
}
