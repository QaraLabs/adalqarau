package repository

import (
	"context"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) DeleteCustomerSupplierPair(ctx context.Context, id int64) error {
	queryBuilder := sq.Update("customer_supplier_pairs").
		Set("is_deleted", true).
		Where(sq.Eq{"id": id})

	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}
