package runtime

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func RunWorker(ctx context.Context, logger *slog.Logger) error {
	return runUntilCancelled(ctx, logger, "worker")
}

func RunScheduler(ctx context.Context, logger *slog.Logger) error {
	return runUntilCancelled(ctx, logger, "scheduler")
}

func runUntilCancelled(ctx context.Context, logger *slog.Logger, name string) error {
	if logger == nil { logger = slog.Default() }
	logger.InfoContext(ctx, "process_started", "process", name)
	<-ctx.Done()
	logger.Info("process_stopped", "process", name)
	return nil
}

func SignalContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
}
