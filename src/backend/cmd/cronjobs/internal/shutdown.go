package internal

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

const (
	defaultGracefulShutdownTimeout = 30 * time.Second
	logFlushDelay                  = 100 * time.Millisecond
)

// WaitForShutdown blocks until a shutdown signal is received, then performs graceful shutdown.
func WaitForShutdown(deps *Dependencies) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	<-sigCh
	logger.Info(deps.Ctx, "Shutdown signal received, starting graceful shutdown...")

	deps.Cancel()

	timeout, err := time.ParseDuration(deps.Config.Cron.Scheduler.GracefulShutdownTimeout)
	if err != nil {
		logger.Warn(deps.Ctx, "Invalid graceful shutdown timeout, using default 30s",
			logger.WithString("timeout", deps.Config.Cron.Scheduler.GracefulShutdownTimeout))
		timeout = defaultGracefulShutdownTimeout
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(deps.Ctx, timeout)
	defer shutdownCancel()

	if shutdownErr := deps.Scheduler.Shutdown(); shutdownErr != nil {
		logger.Error(deps.Ctx, "Error during scheduler shutdown", logger.WithError(shutdownErr))
	} else {
		logger.Info(deps.Ctx, "Scheduler shutdown completed")
	}

	deps.Pool.Close()
	logger.Info(deps.Ctx, "Database connection closed")

	select {
	case <-shutdownCtx.Done():
		logger.Warn(deps.Ctx, "Graceful shutdown timeout reached")
	case <-time.After(logFlushDelay):
		// Small delay to ensure all logs are written
	}

	logger.Info(deps.Ctx, "Application shutdown completed")
}
