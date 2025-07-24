package customer_supplier

import (
	"context"
	"fmt"
)

// GetCompaniesCount returns the total number of companies in the system.
func (r *Repository) GetCompaniesCount(ctx context.Context) (int64, error) {
	const op = "Repository.GetCompaniesCount"

	query := `SELECT COUNT(*) FROM company`

	var count int64
	err := r.pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}
