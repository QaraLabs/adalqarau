package repository

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) GetProblematicContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ProblematicContract, error) {
	const op = "Repository.GetProblematicContracts"

	queryBuilder := squirrel.Select(
		"pc.id",
		"pc.contract_number_sys",
		"pc.crdate::text",
		"pc.pay_date::text",
		"pc.pay_sum",
		"COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types",
		"pc.customer_bin",
		"pc.supplier_bin",
		"pc.fakt_trade_name",
		"pc.status",
		"pc.reason",
		"pc.assigned_to",
		"u.name AS assigned_to_name",
		"c.crdate::text AS last_contract_date",
	).
		From("problematic_contracts pc").
		LeftJoin("contracts c ON pc.id = c.id").
		LeftJoin("users u ON pc.assigned_to = u.username")

	// Apply status filtering:
	// - If Status > 0, filter by specific status
	// - If Status == 0 (UNSPECIFIED), show all statuses (no filter)
	if filter.Status > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"pc.status": filter.Status})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"pc.region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"pc.year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"pc.fakt_trade_name": filter.FaktTradeMethod})
	}

	if !filter.IsFetchAll {
		if !filter.SearchText.IsEmpty() {
			var searchConditions squirrel.And
			if filter.SearchText.Customer != "" {
				searchConditions = append(
					searchConditions,
					squirrel.ILike{"pc.customer_bin": filter.SearchText.Customer + "%"},
				)
			}
			if filter.SearchText.Supplier != "" {
				searchConditions = append(
					searchConditions,
					squirrel.ILike{"pc.supplier_bin": filter.SearchText.Supplier + "%"},
				)
			}
			if filter.SearchText.ID != "" {
				searchConditions = append(
					searchConditions,
					squirrel.ILike{"CAST(pc.id AS TEXT)": filter.SearchText.ID + "%"},
				)
			}
			if len(searchConditions) > 0 {
				queryBuilder = queryBuilder.Where(searchConditions)
			}
		}

		for _, criterion := range filter.SortCriteria {
			queryBuilder = queryBuilder.OrderBy(criterion)
		}

		queryBuilder = queryBuilder.Limit(uint64(filter.Limit)).Offset(uint64(filter.Offset))
	}

	contracts, err := r.fetchProblematicContracts(ctx, queryBuilder)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return contracts, nil
}

func (r *Repository) fetchProblematicContracts(
	ctx context.Context,
	queryBuilder squirrel.SelectBuilder,
) ([]analysis.ProblematicContract, error) {
	const op = "Repository.fetchProblematicContracts"

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var contracts []analysis.ProblematicContract
	for rows.Next() {
		var contract analysis.ProblematicContract
		var actTypes pgtype.Array[string]

		err = rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			&contract.PaySum,
			&actTypes,
			&contract.CustomerBIN,
			&contract.SupplierBIN,
			&contract.FaktTradeName,
			&contract.Status,
			&contract.Reason,
			&contract.AssignedTo,
			&contract.AssignedToName,
			&contract.LastContractDate,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		if actTypes.Valid {
			contract.ActTypes = actTypes.Elements
		} else {
			contract.ActTypes = nil
		}

		contracts = append(contracts, contract)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return contracts, nil
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "Repository.GetAvailableYears"

	const query = "SELECT DISTINCT year FROM problematic_contracts"

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var years []int32
	for rows.Next() {
		var year int32
		if err = rows.Scan(&year); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		years = append(years, year)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (r *Repository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "Repository.GetAvailableFaktTradeMethods"

	const query = "SELECT DISTINCT fakt_trade_name FROM problematic_contracts WHERE fakt_trade_name != ''"

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var faktTradeMethods []string
	for rows.Next() {
		var faktTradeMethod string
		if err = rows.Scan(&faktTradeMethod); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		faktTradeMethods = append(faktTradeMethods, faktTradeMethod)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return faktTradeMethods, nil
}

func (r *Repository) GetTotalProblematicContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "Repository.GetTotalProblematicContractsCount"

	queryBuilder := squirrel.Select("COUNT(*)").
		From("problematic_contracts pc")

	// Apply status filtering (same logic as GetProblematicContracts)
	if filter.Status > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"pc.status": filter.Status})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"pc.region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"pc.year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"pc.fakt_trade_name": filter.FaktTradeMethod})
	}

	if !filter.SearchText.IsEmpty() {
		var searchConditions squirrel.And
		if filter.SearchText.Customer != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"pc.customer_bin": filter.SearchText.Customer + "%"},
			)
		}
		if filter.SearchText.Supplier != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"pc.supplier_bin": filter.SearchText.Supplier + "%"},
			)
		}
		if filter.SearchText.ID != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"CAST(pc.id AS TEXT)": filter.SearchText.ID + "%"},
			)
		}
		if len(searchConditions) > 0 {
			queryBuilder = queryBuilder.Where(searchConditions)
		}
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: build query: %w", op, err)
	}

	var count int64
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%s: scan count: %w", op, err)
	}

	return count, nil
}
