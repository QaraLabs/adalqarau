package contract_diff

import "context"

func (r *Repository) GetTotalContractDiffsCount(ctx context.Context) (int64, error) {
	query := `
        SELECT COUNT(*) FROM contract_diffs WHERE is_deleted = false
    `
	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}
