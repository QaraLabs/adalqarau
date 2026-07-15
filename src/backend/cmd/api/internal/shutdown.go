package internal

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	serverShutdownTimeout = 30 * time.Second
	gracefulShutdownDelay = 2 * time.Second
)

// GracefulShutdownManager manages graceful shutdown of all services.
type GracefulShutdownManager struct {
	shutdownFunctions []func(ctx context.Context) error
	mu                sync.RWMutex
	isShuttingDown    bool
}

// NewGracefulShutdownManager creates a new shutdown manager.
func NewGracefulShutdownManager() *GracefulShutdownManager {
	return &GracefulShutdownManager{
		shutdownFunctions: make([]func(ctx context.Context) error, 0),
	}
}

// AddShutdownFunction adds a function to be called during shutdown.
func (gsm *GracefulShutdownManager) AddShutdownFunction(fn func(ctx context.Context) error) {
	gsm.mu.Lock()
	defer gsm.mu.Unlock()
	gsm.shutdownFunctions = append(gsm.shutdownFunctions, fn)
}

// IsShuttingDown returns true if shutdown is in progress.
func (gsm *GracefulShutdownManager) IsShuttingDown() bool {
	gsm.mu.RLock()
	defer gsm.mu.RUnlock()
	return gsm.isShuttingDown
}

// Shutdown executes all shutdown functions.
func (gsm *GracefulShutdownManager) Shutdown(ctx context.Context) {
	const op = "internal.GracefulShutdownManager.Shutdown"

	gsm.mu.Lock()
	gsm.isShuttingDown = true
	gsm.mu.Unlock()

	logger.Info(ctx, "Starting graceful shutdown...", "op", op)
	time.Sleep(gracefulShutdownDelay)

	ctxShutdown, cancel := context.WithTimeout(ctx, serverShutdownTimeout)
	defer cancel()

	gsm.mu.RLock()
	functions := append([]func(context.Context) error(nil), gsm.shutdownFunctions...)
	gsm.mu.RUnlock()

	for i := len(functions) - 1; i >= 0; i-- {
		if ctxShutdown.Err() != nil {
			logger.Warn(ctx, "Shutdown timeout reached, forcing exit", "op", op)
			return
		}
		if err := functions[i](ctxShutdown); err != nil {
			logger.Error(ctx, "Error during shutdown",
				slog.String("op", op),
				slog.Int("function_index", i),
				logger.WithError(err))
		}
	}
	logger.Info(ctx, "All services shut down gracefully", "op", op)
}

// ShutdownConnectServer shuts down the Connect server and cleans up dependencies.
func ShutdownConnectServer(
	ctx context.Context,
	connectServer *http.Server,
	serveErrors <-chan error,
	deps *Dependencies,
) error {
	const op = "internal.ShutdownConnectServer"

	var shutdownManager *GracefulShutdownManager

	// Use existing shutdown manager from dependencies if available
	if deps != nil && deps.ShutdownManager != nil {
		shutdownManager = deps.ShutdownManager
	}
	if shutdownManager == nil {
		shutdownManager = NewGracefulShutdownManager()
		// Fallback: register database cleanup if not already done
		if deps != nil && deps.Pool != nil {
			SetupDatabaseShutdown(shutdownManager, deps.Pool)
		}
	}

	// Register dependency context cancellation
	if deps != nil {
		shutdownManager.AddShutdownFunction(func(ctx context.Context) error {
			logger.Info(ctx, "Cancelling dependency contexts...", "op", op)
			if deps.Cancel != nil {
				deps.Cancel()
			}
			return nil
		})
	}

	// Register Connect server shutdown
	shutdownManager.AddShutdownFunction(func(ctx context.Context) error {
		logger.Info(ctx, "Shutting down Connect server...", "op", op)
		return connectServer.Shutdown(ctx)
	})

	// Wait for termination signals
	cancelApp := make(chan os.Signal, 1)
	signal.Notify(cancelApp, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(cancelApp)

	var serveErr error
	select {
	case <-cancelApp:
	case serveErr = <-serveErrors:
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			logger.Error(ctx, "Connect server failed", "op", op, logger.WithError(serveErr))
		}
	}

	// Execute graceful shutdown
	shutdownManager.Shutdown(ctx)
	logger.Info(ctx, "All services exited properly", "op", op)
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return fmt.Errorf("connect server: %w", serveErr)
	}
	return nil
}

// SetupDatabaseShutdown sets up proper database connection cleanup.
func SetupDatabaseShutdown(shutdownManager *GracefulShutdownManager, pool *pgxpool.Pool) {
	const op = "internal.SetupDatabaseShutdown"

	shutdownManager.AddShutdownFunction(func(ctx context.Context) error {
		logger.Info(ctx, "Closing database connection pool...", "op", op)
		pool.Close()
		return nil
	})
}
