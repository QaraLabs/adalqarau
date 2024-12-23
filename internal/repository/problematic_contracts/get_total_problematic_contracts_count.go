package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (r *Repository) GetTotalProblematicContractsCount(ctx context.Context, filter models.GetIndicatorFilter) (int64, error) {
	query := `
        SELECT COUNT(*)
        FROM problematic_contracts
        WHERE is_deleted = false
    `
	if filter.SearchText != "" {
		query += ` AND (customer_bin ILIKE '%` + filter.SearchText + `%'`
		query += ` OR supplier_bin ILIKE '%` + filter.SearchText + `%'`
		query += ` OR CAST(id AS TEXT) ILIKE '%` + filter.SearchText + `%')`
	}

	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}
