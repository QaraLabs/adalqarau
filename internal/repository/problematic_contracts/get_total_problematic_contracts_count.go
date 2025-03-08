package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/Masterminds/squirrel"
)

func (r *Repository) GetTotalProblematicContractsCount(ctx context.Context, filter models.GetIndicatorFilter) (int64, error) {
	queryBuilder := squirrel.Select("COUNT(*)").
		From("problematic_contracts").
		Where(squirrel.Eq{"status": models.InReview})

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"fakt_trade_name": filter.FaktTradeMethod})
	}

	if filter.SearchText != "" {
		queryBuilder = queryBuilder.Where(squirrel.Or{
			squirrel.ILike{"customer_bin": filter.SearchText + "%"},
			squirrel.ILike{"supplier_bin": filter.SearchText + "%"},
			squirrel.ILike{"CAST(id AS TEXT)": filter.SearchText + "%"},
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
