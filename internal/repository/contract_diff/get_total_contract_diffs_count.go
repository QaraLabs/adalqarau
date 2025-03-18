package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) GetTotalContractDiffsCount(ctx context.Context, filter models.GetIndicatorFilter) (int64, error) {
	queryBuilder := sq.Select("COUNT(*)").
		From("contract_diffs AS cd")

	if !filter.Hidden {
		queryBuilder = queryBuilder.Where(sq.Eq{"cd.status": models.InReview})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(sq.Eq{"cd.region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(sq.Eq{"cd.year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(sq.Eq{"cd.fakt_trade_name": filter.FaktTradeMethod})
	}

	if !filter.SearchText.IsEmpty() {
		queryBuilder = queryBuilder.Where(sq.And{
			sq.ILike{"cd.customer_bin": filter.SearchText.Customer + "%"},
			sq.ILike{"cd.supplier_bin": filter.SearchText.Supplier + "%"},
			sq.ILike{"CAST(cd.id AS TEXT)": filter.SearchText.ID + "%"},
		})
	}

	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}
