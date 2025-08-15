package internal

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"google.golang.org/grpc"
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
	gsm.mu.Lock()
	gsm.isShuttingDown = true
	gsm.mu.Unlock()

	logger.Info(ctx, "Starting graceful shutdown...")
	time.Sleep(gracefulShutdownDelay)

	ctxShutdown, cancel := context.WithTimeout(ctx, serverShutdownTimeout)
	defer cancel()

	var wg sync.WaitGroup
	for i, fn := range gsm.shutdownFunctions {
		wg.Add(1)
		go func(index int, shutdownFn func(ctx context.Context) error) {
			defer wg.Done()
			if err := shutdownFn(ctxShutdown); err != nil {
				logger.Error(ctx, "Error during shutdown",
					logger.WithString("function_index", string(rune(index))),
					logger.WithError(err))
			}
		}(i, fn)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		logger.Info(ctx, "All services shut down gracefully")
	case <-ctxShutdown.Done():
		logger.Warn(ctx, "Shutdown timeout reached, forcing exit")
	}
}

func ShutdownServers(ctx context.Context, grpcServer *grpc.Server, httpServer *http.Server) {
	shutdownManager := NewGracefulShutdownManager()

	shutdownManager.AddShutdownFunction(func(ctx context.Context) error {
		logger.Info(ctx, "Shutting down gRPC server...")
		grpcServer.GracefulStop()
		return nil
	})

	shutdownManager.AddShutdownFunction(func(ctx context.Context) error {
		logger.Info(ctx, "Shutting down HTTP server...")
		return httpServer.Shutdown(ctx)
	})

	cancelApp := make(chan os.Signal, 1)
	signal.Notify(cancelApp, os.Interrupt, syscall.SIGTERM)
	<-cancelApp

	shutdownManager.Shutdown(ctx)
	logger.Info(ctx, "Servers exited properly")
}

// ShutdownServersWithDependencies shuts down servers and cleans up dependencies.
func ShutdownServersWithDependencies(
	ctx context.Context,
	grpcServer *grpc.Server,
	httpServer *http.Server,
	deps *Dependencies,
) {
	var shutdownManager *GracefulShutdownManager

	// Use existing shutdown manager from dependencies if available
	if deps != nil && deps.ShutdownManager != nil {
		shutdownManager = deps.ShutdownManager
	} else {
		shutdownManager = NewGracefulShutdownManager()
		// Fallback: register database cleanup if not already done
		if deps != nil && deps.Pool != nil {
			SetupDatabaseShutdown(shutdownManager, deps.Pool)
		}
	}

	// Register dependency context cancellation
	if deps != nil {
		shutdownManager.AddShutdownFunction(func(ctx context.Context) error {
			logger.Info(ctx, "Cancelling dependency contexts...")
			if deps.Cancel != nil {
				deps.Cancel()
			}
			return nil
		})
	}

	// Register server shutdowns
	shutdownManager.AddShutdownFunction(func(ctx context.Context) error {
		logger.Info(ctx, "Shutting down gRPC server...")
		grpcServer.GracefulStop()
		return nil
	})

	shutdownManager.AddShutdownFunction(func(ctx context.Context) error {
		logger.Info(ctx, "Shutting down HTTP server...")
		return httpServer.Shutdown(ctx)
	})

	// Wait for termination signals
	cancelApp := make(chan os.Signal, 1)
	signal.Notify(cancelApp, os.Interrupt, syscall.SIGTERM)
	<-cancelApp

	// Execute graceful shutdown
	shutdownManager.Shutdown(ctx)
	logger.Info(ctx, "All services exited properly")
}

// SetupDatabaseShutdown sets up proper database connection cleanup.
func SetupDatabaseShutdown(shutdownManager *GracefulShutdownManager, pool *database.Pool) {
	shutdownManager.AddShutdownFunction(func(ctx context.Context) error {
		logger.Info(ctx, "Closing database connection pool...")
		pool.Close()
		return nil
	})
}
