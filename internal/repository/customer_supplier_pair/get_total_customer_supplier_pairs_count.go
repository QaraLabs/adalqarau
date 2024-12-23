package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (r *Repository) GetTotalCustomerSupplierPairsCount(ctx context.Context, filter models.GetIndicatorFilter) (int64, error) {
	CustomerSupplier := `
        SELECT COUNT(*) FROM customer_supplier_pairs WHERE is_deleted = false AND hidden = false
    `
	if filter.SearchText != "" {
		CustomerSupplier += ` AND (customer_bin ILIKE '%` + filter.SearchText + `%'`
		CustomerSupplier += ` OR supplier_bin ILIKE '%` + filter.SearchText + `%'`
		CustomerSupplier += ` OR CAST(id AS TEXT) ILIKE '%` + filter.SearchText + `%')`
	}

	var count int64
	err := r.db.QueryRowContext(ctx, CustomerSupplier).Scan(&count)
	return count, err
}
