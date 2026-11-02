package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
)

const (
	serverShutdownTimeout = 30 * time.Second
	gracefulShutdownDelay = 2 * time.Second
)

// connectionCloser is the step after requests drain. *pgxpool.Pool implements it.
type connectionCloser interface {
	Close()
}

// ShutdownConnectServer waits for ctx to end or the server to stop, then shuts
// down in order: in-flight requests drain, then connections close. Background
// work needs no step of its own: it stops with ctx, and the runtime bounds the
// whole process.
//
// A drain that runs out of time leaves connections open here, and the deferred
// pool.Close in Run closes them.
func ShutdownConnectServer(
	ctx context.Context,
	logger *slog.Logger,
	connectServer *http.Server,
	serveErrors <-chan error,
	connections connectionCloser,
) error {
	const op = "internal.ShutdownConnectServer"

	var serveErr error
	select {
	case <-ctx.Done():
	case serveErr = <-serveErrors:
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			logger.ErrorContext(ctx, "Connect server failed", "op", op, logging.WithError(serveErr))
		}
	}

	logger.InfoContext(ctx, "Starting graceful shutdown...", "op", op)
	time.Sleep(gracefulShutdownDelay)

	// ctx is already canceled on the normal path; the drain needs its own budget.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), serverShutdownTimeout)
	defer cancel()

	logger.InfoContext(ctx, "Shutting down Connect server...", "op", op)
	if err := connectServer.Shutdown(shutdownCtx); err != nil {
		logger.ErrorContext(ctx, "Error during shutdown", slog.String("op", op), logging.WithError(err))
	}

	if shutdownCtx.Err() != nil {
		logger.WarnContext(ctx, "Shutdown timeout reached, forcing exit", "op", op)
	} else {
		logger.InfoContext(ctx, "Closing database connection pool...", "op", op)
		connections.Close()
		logger.InfoContext(ctx, "All services shut down gracefully", "op", op)
	}

	logger.InfoContext(ctx, "All services exited properly", "op", op)
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return fmt.Errorf("connect server: %w", serveErr)
	}
	return nil
}
