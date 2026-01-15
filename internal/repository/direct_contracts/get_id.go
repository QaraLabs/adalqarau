package direct_contracts

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetLastProcessedID(ctx context.Context, entityType string) (int64, error) {
	var lastID int64
	query := `SELECT last_processed_id FROM cron_info WHERE entity_type = $1`
	err := r.pool.QueryRow(ctx, query, entityType).Scan(&lastID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return lastID, nil
}
