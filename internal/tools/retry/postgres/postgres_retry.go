package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/retry"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// PostgreSQL error codes for transient failures that should be retried.
const (
	SerializationFailure        = "40001" // Serialization failure
	DeadlockDetected            = "40P01" // Deadlock detected
	ConnectionException         = "08000" // Connection exception
	ConnectionFailure           = "08006" // Connection failure
	ConnectionDoesNotExist      = "08003" // Connection does not exist
	SQLServerRejectedConnection = "08004" // SQL server rejected connection
)

// Retry configuration constants.
const (
	maxRetries    = 5    // Maximum number of retry attempts
	baseDelayMs   = 50   // Base delay in milliseconds
	maxDelayMs    = 2000 // Maximum delay in milliseconds
	backoffFactor = 1.5  // Backoff multiplication factor
)

// IsRetryableError checks if a PostgreSQL error is retryable.
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Check for pgconn.PgError (PostgreSQL specific errors)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return isRetryablePgError(pgErr)
	}

	// Check for connection errors
	if errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled) {
		return false // Don't retry context errors
	}

	// Check for other connection-related errors
	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "connection") ||
		strings.Contains(errMsg, "network") ||
		strings.Contains(errMsg, "timeout")
}

// isRetryablePgError checks if a PostgreSQL error code is retryable.
func isRetryablePgError(pgErr *pgconn.PgError) bool {
	switch pgErr.Code {
	case SerializationFailure,
		DeadlockDetected,
		ConnectionException,
		ConnectionFailure,
		ConnectionDoesNotExist,
		SQLServerRejectedConnection:
		return true
	default:
		return false
	}
}

// RetryableOperation wraps a database operation with retry logic for PostgreSQL.
type RetryableOperation func(ctx context.Context) error

// RetryTransactionOperation wraps a transaction operation with retry logic.
type RetryTransactionOperation func(tx pgx.Tx) error

// NewPostgresRetrier creates a retrier configured specifically for PostgreSQL operations.
func NewPostgresRetrier() *retry.Retrier {
	config := retry.DefaultConfig()
	config.MaxRetries = maxRetries
	config.BaseDelay = baseDelayMs * time.Millisecond
	config.MaxDelay = maxDelayMs * time.Millisecond
	config.BackoffFactor = backoffFactor
	config.EnableCircuitBreaker = false // Disable circuit breaker for database ops

	return retry.New(config)
}

// RetryDatabaseOperation executes a database operation with retry logic.
func RetryDatabaseOperation(ctx context.Context, operation RetryableOperation) error {
	retrier := NewPostgresRetrier()
	return retrier.Do(ctx, func(ctx context.Context) error {
		return operation(ctx)
	})
}

// RetryTransaction executes a transaction operation with retry logic for serialization failures.
func RetryTransaction(
	ctx context.Context,
	pool interface {
		Begin(context.Context) (pgx.Tx, error)
	},
	operation RetryTransactionOperation,
) error {
	retrier := NewPostgresRetrier()
	return retrier.Do(ctx, func(ctx context.Context) error {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer func() {
			if err != nil {
				if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
					// Log rollback error but don't overwrite original error
					// Combined error would be too complex for this context
					_ = rollbackErr
				}
			}
		}()

		// Set consistent isolation level
		if _, err = tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL READ COMMITTED"); err != nil {
			return err
		}

		if err = operation(tx); err != nil {
			return err
		}

		if err = tx.Commit(ctx); err != nil {
			return err
		}

		return nil
	})
}
