// Command analytics runs the analytics service.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analyticsservice"
)

func main() {
	os.Exit(run())
}

func run() int {
	cfg, err := analyticsservice.FromEnv()
	if err != nil {
		slog.Error("analytics cannot start", slog.String("error", err.Error()))
		return 1
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err = analyticsservice.Run(ctx, cfg, logger); err != nil {
		logger.Error("analytics stopped", slog.String("error", err.Error()))
		return 1
	}
	return 0
}
