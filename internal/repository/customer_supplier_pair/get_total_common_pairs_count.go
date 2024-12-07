package repository

import "context"

func (r *Repository) GetTotalCustomerSupplierPairsCount(ctx context.Context) (int64, error) {
	CustomerSupplier := `
        SELECT COUNT(*) FROM customer_supplier_pairs WHERE is_deleted = false AND hidden = false
    `
	var count int64
	err := r.db.QueryRowContext(ctx, CustomerSupplier).Scan(&count)
	return count, err
}
