package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/dawoodalbarakani/momken-forge/internal/runtime"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := runtime.SignalContext(context.Background())
	defer stop()
	if err := runtime.RunWorker(ctx, logger); err != nil {
		logger.Error("worker_stopped_with_error", "error", err)
		os.Exit(1)
	}
}
