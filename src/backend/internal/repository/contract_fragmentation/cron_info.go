package contract_fragmentation

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const entityTypeContractFragmentation = "contract_fragmentation"

func (r *Repository) GetLastProcessedID(ctx context.Context, entityType string) (int64, error) {
	var lastID int64
	query := `SELECT last_processed_id FROM cron_info WHERE entity_type = $1`
	err := r.pool.QueryRow(ctx, query, entityType).Scan(&lastID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("get last processed id: %w", err)
	}
	return lastID, nil
}

func (r *Repository) UpdateLastProcessedID(ctx context.Context, entityType string, id int64) error {
	query := `
		INSERT INTO cron_info (entity_type, last_processed_id)
		VALUES ($1, $2)
		ON CONFLICT (entity_type) DO UPDATE
		SET last_processed_id = $2
	`
	_, err := r.pool.Exec(ctx, query, entityType, id)
	if err != nil {
		return fmt.Errorf("update last processed id: %w", err)
	}
	return nil
}

func (r *Repository) GetLastProcessedContractID(ctx context.Context) (int64, error) {
	return r.GetLastProcessedID(ctx, entityTypeContractFragmentation)
}

func (r *Repository) UpdateLastProcessedContractID(ctx context.Context, id int64) error {
	return r.UpdateLastProcessedID(ctx, entityTypeContractFragmentation, id)
}

func (r *Repository) GetMaxContractID(ctx context.Context) (int64, error) {
	const query = "SELECT COALESCE(MAX(id), 0) FROM contracts"
	var maxID int64
	if err := r.pool.QueryRow(ctx, query).Scan(&maxID); err != nil {
		return 0, fmt.Errorf("get max contract id: %w", err)
	}
	return maxID, nil
}
