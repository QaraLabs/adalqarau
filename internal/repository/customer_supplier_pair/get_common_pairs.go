package repository

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (r *CustomerSupplierPairRepository) GetCommonPairs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplierPair, error) {
	queryBuilder := r.sb.Select(
		"id",
		"customer_bin",
		"supplier_bin",
		"count",
		"customer_percentage",
		"supplier_percentage",
	).
		From("customer_supplier_pairs").
		Where(squirrel.Eq{"is_deleted": false, "hidden": false})

	for _, criterion := range sortCriteria {
		queryBuilder = queryBuilder.OrderBy(criterion)
	}

	queryBuilder = queryBuilder.Limit(uint64(limit)).Offset(uint64(offset))

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pairs []models.CustomerSupplierPair
	for rows.Next() {
		var pair models.CustomerSupplierPair
		err := rows.Scan(
			&pair.ID,
			&pair.CustomerBIN,
			&pair.SupplierBIN,
			&pair.Count,
			&pair.CustomerPercentage,
			&pair.SupplierPercentage,
		)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, pair)
	}
	return pairs, nil
}
