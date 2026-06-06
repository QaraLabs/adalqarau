package contract

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewContractRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
}

// WithTx executes a function within a transaction with consistent isolation level and retry logic.
func (r *Repository) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	const op = "contract.Repository.WithTx"

	if err := postgres.RetryTransaction(ctx, r.pool, fn); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// WithTxNoRetry executes a function within a transaction without retry logic (for operations that shouldn't be retried).
func (r *Repository) WithTxNoRetry(ctx context.Context, fn func(tx pgx.Tx) error) error {
	const op = "contract.Repository.WithTxNoRetry"

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: failed to begin transaction: %w", op, err)
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
				err = fmt.Errorf(
					"%s: rollback failed: %w, original error: %w",
					op,
					rollbackErr,
					err,
				)
			}
		}
	}()

	// Set isolation level for consistency
	if _, err = tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL READ COMMITTED"); err != nil {
		return fmt.Errorf("%s: failed to set transaction isolation level: %w", op, err)
	}

	if err = fn(tx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: failed to commit transaction: %w", op, err)
	}

	return nil
}
