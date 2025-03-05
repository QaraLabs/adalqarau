package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) GetTotalProblematicContractsCount(ctx context.Context, filter models.GetIndicatorFilter) (int64, error) {
	queryBuilder := sq.Select("COUNT(*)").
		From("problematic_contracts").
		Where(sq.Eq{"status": models.InReview})

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(sq.Eq{"region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(sq.Eq{"year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(sq.Eq{"fakt_trade_name": filter.FaktTradeMethod})
	}

	if filter.SearchText != "" {
		queryBuilder = queryBuilder.Where(sq.Or{
			sq.ILike{"customer_bin": filter.SearchText + "%"},
			sq.ILike{"supplier_bin": filter.SearchText + "%"},
			sq.ILike{"CAST(id AS TEXT)": filter.SearchText + "%"},
		})
	}

	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	err = r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	return count, err
}
