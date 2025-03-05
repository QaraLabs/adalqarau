package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
	"github.com/lib/pq"
)

func (r *Repository) GetProblematicContracts(ctx context.Context, filter models.GetIndicatorFilter) ([]models.ProblematicContract, error) {
	queryBuilder := sq.Select(
		"id",
		"contract_number_sys",
		"crdate",
		"pay_date",
		"pay_sum",
		"COALESCE(act_types, ARRAY[]::text[]) AS act_types",
		"customer_bin",
		"supplier_bin",
		"fakt_trade_name",
	).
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

	if !filter.IsFetchAll {
		if filter.SearchText != "" {
			queryBuilder = queryBuilder.Where(
				sq.Or{
					sq.ILike{"customer_bin": filter.SearchText + "%"},
					sq.ILike{"supplier_bin": filter.SearchText + "%"},
					sq.ILike{"CAST(id AS TEXT)": filter.SearchText + "%"},
				},
			)
		}

		for _, criterion := range filter.SortCriteria {
			queryBuilder = queryBuilder.OrderBy(criterion)
		}

		queryBuilder = queryBuilder.Limit(uint64(filter.Limit)).Offset(uint64(filter.Offset))
	}
	return r.fetchProblematicContracts(ctx, queryBuilder)
}

func (r *Repository) fetchProblematicContracts(ctx context.Context, queryBuilder sq.SelectBuilder) ([]models.ProblematicContract, error) {
	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []models.ProblematicContract
	for rows.Next() {
		var contract models.ProblematicContract
		err := rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			&contract.PaySum,
			pq.Array(&contract.ActTypes),
			&contract.CustomerBIN,
			&contract.SupplierBIN,
			&contract.FaktTradeName,
		)
		if err != nil {
			return nil, err
		}
		contracts = append(contracts, contract)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return contracts, nil
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	query := sq.Select("DISTINCT year").From("problematic_contracts")
	rows, err := query.RunWith(r.db).QueryContext(ctx)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var years []int32
	for rows.Next() {
		var year int32
		if err := rows.Scan(&year); err != nil {
			return nil, err
		}
		years = append(years, year)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return years, nil
}

func (r *Repository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	query, args, err := sq.Select("DISTINCT fakt_trade_name").
		From("problematic_contracts").
		Where(sq.NotEq{"fakt_trade_name": ""}).
		PlaceholderFormat(sq.Dollar).ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var faktTradeMethods []string
	for rows.Next() {
		var faktTradeMethod string
		if err := rows.Scan(&faktTradeMethod); err != nil {
			return nil, err
		}
		faktTradeMethods = append(faktTradeMethods, faktTradeMethod)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return faktTradeMethods, nil
}
