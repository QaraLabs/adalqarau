package contract

import "context"

// DeleteCronInfo deletes the cron_info entry for the given entity type.
func (r *Repository) DeleteCronInfo(ctx context.Context, entityType string) error {
	query := `DELETE FROM cron_info WHERE entity_type = $1`
	_, err := r.pool.Exec(ctx, query, entityType)
	return err
}
