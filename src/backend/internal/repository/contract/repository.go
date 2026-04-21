package contract

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry/postgres"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	pool    database.DBPool
	queries *db.Queries
}

func NewContractRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
}

// WithTx executes a function within a transaction with consistent isolation level and retry logic.
func (r *Repository) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	return postgres.RetryTransaction(ctx, r.pool, fn)
}

// WithTxNoRetry executes a function within a transaction without retry logic (for operations that shouldn't be retried).
func (r *Repository) WithTxNoRetry(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
				err = fmt.Errorf("rollback failed: %w, original error: %w", rollbackErr, err)
			}
		}
	}()

	// Set isolation level for consistency
	if _, err = tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL READ COMMITTED"); err != nil {
		return fmt.Errorf("failed to set transaction isolation level: %w", err)
	}

	if err = fn(tx); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
