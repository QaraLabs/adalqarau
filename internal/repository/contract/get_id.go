package contract

import (
	"context"
	"database/sql"
)

func (r *Repository) GetLastProcessedID(ctx context.Context, entityType string) (int64, error) {
	var lastID int64
	query := `SELECT last_processed_id FROM cron_info WHERE entity_type = $1`
	err := r.db.QueryRowContext(ctx, query, entityType).Scan(&lastID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	return lastID, nil
}

func (r *Repository) GetAllContractIDs(ctx context.Context) ([]int64, error) {
	var ids []int64
	query := `SELECT id FROM contracts`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}
