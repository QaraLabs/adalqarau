package repository

import "context"

func (r *CustomerSupplierPairRepository) GetTotalCommonPairsCount(ctx context.Context) (int64, error) {
	query := `
        SELECT COUNT(*) FROM customer_supplier_pairs WHERE is_deleted = false AND hidden = false
    `
	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}
