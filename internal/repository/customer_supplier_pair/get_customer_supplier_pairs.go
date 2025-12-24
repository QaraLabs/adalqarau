package repository

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/Masterminds/squirrel"
)

func (r *Repository) GetCustomerSupplierPairs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.CustomerSupplierPair, error) {
	const op = "Repository.GetCustomerSupplierPairs"

	queryBuilder := r.sb.Select(
		"csp.id",
		"csp.customer_bin",
		"csp.supplier_bin",
		"csp.count",
		"csp.customer_percentage",
		"csp.supplier_percentage",
		"csp.status",
		"csp.reason",
		"csp.assigned_to",
		"u.name AS assigned_to_name",
		"csp.hidden",
	).
		From("customer_supplier_pairs AS csp").
		LeftJoin("users AS u ON csp.assigned_to = u.username")

	// Apply status filtering:
	// - If Status > 0, filter by specific status
	// - If Status == 0 and Hidden == false, default to IN_REVIEW (backward compatible)
	// - If Hidden == true, show all (for exports)
	if filter.Status > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"csp.status": filter.Status})
	} else if !filter.Hidden {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"csp.status": common.InReview})
		queryBuilder = queryBuilder.Where(squirrel.Eq{"csp.hidden": false})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"csp.region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"csp.year": filter.Year})
	}

	if !filter.IsFetchAll {
		if !filter.SearchText.IsEmpty() {
			queryBuilder = queryBuilder.Where(squirrel.And{
				squirrel.ILike{"csp.customer_bin": filter.SearchText.Customer + "%"},
				squirrel.ILike{"csp.supplier_bin": filter.SearchText.Supplier + "%"},
				squirrel.ILike{"CAST(csp.id AS TEXT)": filter.SearchText.ID + "%"},
			})
		}
		for _, criterion := range filter.SortCriteria {
			queryBuilder = queryBuilder.OrderBy(criterion)
		}

		queryBuilder = queryBuilder.Limit(uint64(filter.Limit)).Offset(uint64(filter.Offset))
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var pairs []analysis.CustomerSupplierPair
	for rows.Next() {
		var pair analysis.CustomerSupplierPair
		if err = rows.Scan(
			&pair.ID,
			&pair.CustomerBIN,
			&pair.SupplierBIN,
			&pair.Count,
			&pair.CustomerPercentage,
			&pair.SupplierPercentage,
			&pair.Status,
			&pair.Reason,
			&pair.AssignedTo,
			&pair.AssignedToName,
			&pair.Hidden,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		pairs = append(pairs, pair)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pairs, nil
}

func (r *Repository) GetTotalCustomerSupplierPairsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	queryBuilder := r.sb.Select("COUNT(*)").
		From("customer_supplier_pairs")

	// Apply status filtering (same logic as GetCustomerSupplierPairs)
	if filter.Status > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"status": filter.Status})
	} else if !filter.Hidden {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"status": common.InReview})
		queryBuilder = queryBuilder.Where(squirrel.Eq{"hidden": false})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"year": filter.Year})
	}

	if !filter.SearchText.IsEmpty() {
		queryBuilder = queryBuilder.Where(squirrel.And{
			squirrel.ILike{"customer_bin": filter.SearchText.Customer + "%"},
			squirrel.ILike{"supplier_bin": filter.SearchText.Supplier + "%"},
			squirrel.ILike{"CAST(id AS TEXT)": filter.SearchText.ID + "%"},
		})
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}
