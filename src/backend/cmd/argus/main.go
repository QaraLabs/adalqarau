// Command argus runs the Argus data service.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/argusservice"
)

func main() {
	os.Exit(run())
}

func run() int {
	cfg, err := argusservice.FromEnv()
	if err != nil {
		slog.Error("argus cannot start", slog.String("error", err.Error()))
		return 1
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err = argusservice.Run(ctx, cfg, logger); err != nil {
		logger.Error("argus stopped", slog.String("error", err.Error()))
		return 1
	}
	return 0
}
