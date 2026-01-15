package direct_contracts

import "context"

func (r *Repository) UpdateLastProcessedID(
	ctx context.Context,
	entityType string,
	lastID int64,
) error {
	query := `
        INSERT INTO cron_info (entity_type, last_processed_id)
        VALUES ($1, $2)
        ON CONFLICT (entity_type) DO UPDATE
        SET last_processed_id = $2
    `
	_, err := r.pool.Exec(ctx, query, entityType, lastID)
	return err
}
