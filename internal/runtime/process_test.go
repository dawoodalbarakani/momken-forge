package runtime

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"
)

func TestProcessesStopOnCancellation(t *testing.T) {
	tests := []struct {
		name string
		run func(context.Context, *slog.Logger) error
	}{
		{"worker", RunWorker},
		{"scheduler", RunScheduler},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error, 1)
			go func() {
				done <- tt.run(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)))
			}()
			cancel()
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(time.Second):
				t.Fatal("process did not stop after cancellation")
			}
		})
	}
}
