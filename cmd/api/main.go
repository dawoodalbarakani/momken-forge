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
	"golang.org/x/sync/errgroup"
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
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		logger.Info("api_listening", "address", cfg.HTTPAddr, "environment", cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) { return err }
		return nil
	})
	group.Go(func() error {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})
	return group.Wait()
}
