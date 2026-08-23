package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry"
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
	maxRetries  = 5    // Maximum number of retry attempts
	baseDelayMs = 50   // Base delay in milliseconds
	maxDelayMs  = 2000 // Maximum delay in milliseconds

)

// IsRetryableError checks if a PostgreSQL error is retryable.
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Check for pgconn.PgError (PostgreSQL specific errors)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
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

// RetryDatabaseOperation executes a database operation with retry logic.

type TransactionQueries interface {
	SetTransactionReadCommitted(context.Context) error
}

// RetryTransaction executes a transaction operation with retry logic for serialization failures.
func RetryTransaction(
	ctx context.Context,
	pool interface {
		Begin(context.Context) (pgx.Tx, error)
	},
	queriesForTx func(pgx.Tx) TransactionQueries,
	operation RetryTransactionOperation,
) error {
	const op = "postgres.RetryTransaction"

	retrier := retry.New(retry.Config{
		MaxRetries:    maxRetries,
		BaseDelay:     baseDelayMs * time.Millisecond,
		MaxDelay:      maxDelayMs * time.Millisecond,
		BackoffFactor: retry.DefaultBackoffFactor,
		RetryIf:       IsRetryableError,
	})
	if err := retrier.Do(ctx, func(context.Context) error {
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

		if err = queriesForTx(tx).SetTransactionReadCommitted(ctx); err != nil {
			return err
		}

		if err = operation(tx); err != nil {
			return err
		}

		if err = tx.Commit(ctx); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
