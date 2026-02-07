package contract

import (
	"context"
	"errors"
	"time"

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

func (r *Repository) GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error) {
	var lastSyncTime *time.Time
	query := `SELECT last_sync_time FROM cron_info WHERE entity_type = $1`
	err := r.pool.QueryRow(ctx, query, entityType).Scan(&lastSyncTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Default to 7 days ago for first sync
			return time.Now().AddDate(0, 0, -7), nil
		}
		return time.Time{}, err
	}
	if lastSyncTime == nil {
		// Default to 7 days ago if null
		return time.Now().AddDate(0, 0, -7), nil
	}
	return *lastSyncTime, nil
}

func (r *Repository) UpdateLastSyncTime(
	ctx context.Context,
	entityType string,
	syncTime time.Time,
) error {
	query := `
		INSERT INTO cron_info (entity_type, last_sync_time)
		VALUES ($1, $2)
		ON CONFLICT (entity_type) DO UPDATE
		SET last_sync_time = $2
	`
	_, err := r.pool.Exec(ctx, query, entityType, syncTime)
	return err
}

func (r *Repository) GetAllContractIDs(ctx context.Context) ([]int64, error) {
	var ids []int64
	query := `SELECT id FROM contracts`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}
