package repository

import "context"

func (r *CustomerSupplierPairRepository) DeleteCustomerSupplierPair(ctx context.Context, id int64) error {
	query := `
        UPDATE customer_supplier_pairs
				SET is_deleted = true
        WHERE id = $1
    `
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
