package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/Masterminds/squirrel"
	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) GetCustomerSupplierPairs(ctx context.Context, filter models.GetIndicatorFilter) ([]models.CustomerSupplierPair, error) {
	queryBuilder := r.sb.Select(
		"id",
		"customer_bin",
		"supplier_bin",
		"count",
		"customer_percentage",
		"supplier_percentage",
	).
		From("customer_supplier_pairs").
		Where(squirrel.Eq{"status": models.InReview, "hidden": false})

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(sq.Eq{"year": filter.Year})
	}

	if !filter.IsFetchAll {
		if filter.SearchText != "" {
			queryBuilder = queryBuilder.Where(squirrel.Or{
				squirrel.ILike{"customer_bin": filter.SearchText + "%"},
				squirrel.ILike{"supplier_bin": filter.SearchText + "%"},
				squirrel.ILike{"CAST(id AS TEXT)": filter.SearchText + "%"},
			})
		}
		for _, criterion := range filter.SortCriteria {
			queryBuilder = queryBuilder.OrderBy(criterion)
		}

		queryBuilder = queryBuilder.Limit(uint64(filter.Limit)).Offset(uint64(filter.Offset))
	}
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
