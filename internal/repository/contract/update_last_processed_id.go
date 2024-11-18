package contract

import "context"

func (r *ContractRepository) UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error {
	query := `
        INSERT INTO cron_info (entity_type, last_processed_id)
        VALUES ($1, $2)
        ON CONFLICT (entity_type) DO UPDATE
        SET last_processed_id = $2
    `
	_, err := r.db.ExecContext(ctx, query, entityType, lastID)
	return err
}
