package repository

import "context"

func (r *Repository) GetTotalProblematicContractsCount(ctx context.Context) (int64, error) {
	query := `
        SELECT COUNT(*)
        FROM problematic_contracts
        WHERE is_deleted = false
    `

	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}
