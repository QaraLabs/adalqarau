package dumping_contracts

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/Masterminds/squirrel"
)

func (r *Repository) GetDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.DumpingContract, error) {
	const op = "Repository.GetDumpingContracts"

	queryBuilder := squirrel.Select(
		"dc.id",
		"dc.dumping_percentage",
		"dc.total_planned_sum",
		"dc.total_contract_sum",
		"dc.fakt_trade_name",
		"dc.customer_bin",
		"dc.supplier_bin",
		"dc.region_id",
		"dc.year",
		"dc.status",
		"COALESCE(dc.reason,'')",
		"dc.assigned_to",
		"u.name AS assigned_to_name",
		"c.crdate::text AS last_contract_date",
	).From("dumping_contracts dc").
		LeftJoin("contracts c ON dc.id = c.id").
		LeftJoin("users u ON dc.assigned_to = u.username")

	// Apply status filtering:
	// - If Status > 0, filter by specific status
	// - If Status == 0 (UNSPECIFIED), show all statuses (no filter)
	if filter.Status > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"dc.status": filter.Status})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"dc.region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"dc.year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"dc.fakt_trade_name": filter.FaktTradeMethod})
	}

	if !filter.SearchText.IsEmpty() {
		var searchConditions squirrel.And
		if filter.SearchText.Customer != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"dc.customer_bin": filter.SearchText.Customer + "%"},
			)
		}
		if filter.SearchText.Supplier != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"dc.supplier_bin": filter.SearchText.Supplier + "%"},
			)
		}
		if filter.SearchText.ID != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"CAST(dc.id AS TEXT)": filter.SearchText.ID + "%"},
			)
		}
		if len(searchConditions) > 0 {
			queryBuilder = queryBuilder.Where(searchConditions)
		}
	}

	if !filter.IsFetchAll {
		if len(filter.SortCriteria) > 0 {
			for _, criterion := range filter.SortCriteria {
				queryBuilder = queryBuilder.OrderBy(criterion)
			}
		} else {
			queryBuilder = queryBuilder.OrderBy("dc.id DESC")
		}

		queryBuilder = queryBuilder.Limit(uint64(filter.Limit)).Offset(uint64(filter.Offset))
	}

	contracts, err := r.fetchDumpingContracts(ctx, queryBuilder)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return contracts, nil
}

func (r *Repository) fetchDumpingContracts(
	ctx context.Context,
	queryBuilder squirrel.SelectBuilder,
) ([]analysis.DumpingContract, error) {
	const op = "Repository.fetchDumpingContracts"

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to build SQL: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	defer rows.Close()

	var contracts []analysis.DumpingContract
	for rows.Next() {
		var contract analysis.DumpingContract

		err = rows.Scan(
			&contract.ID,
			&contract.DumpingPercentage,
			&contract.TotalPlannedSum,
			&contract.TotalContractSum,
			&contract.FaktTradeName,
			&contract.CustomerBIN,
			&contract.SupplierBIN,
			&contract.RegionID,
			&contract.Year,
			&contract.Status,
			&contract.Reason,
			&contract.AssignedTo,
			&contract.AssignedToName,
			&contract.LastContractDate,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: failed to scan row: %w", op, err)
		}

		contracts = append(contracts, contract)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: error iterating rows: %w", op, err)
	}

	return contracts, nil
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "Repository.GetAvailableYears"

	const query = "SELECT DISTINCT year FROM dumping_contracts ORDER BY year ASC"

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var years []int32
	for rows.Next() {
		var year int32
		err = rows.Scan(&year)
		if err != nil {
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

	const query = "SELECT DISTINCT fakt_trade_name FROM dumping_contracts WHERE fakt_trade_name != '' ORDER BY fakt_trade_name ASC"

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var faktTradeNames []string
	for rows.Next() {
		var faktTradeName string
		err = rows.Scan(&faktTradeName)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		faktTradeNames = append(faktTradeNames, faktTradeName)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return faktTradeNames, nil
}

func (r *Repository) GetTotalDumpingContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	queryBuilder := squirrel.Select("COUNT(*)").
		From("dumping_contracts AS dc")

	// Apply status filtering (same logic as GetDumpingContracts)
	if filter.Status > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"dc.status": filter.Status})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"dc.region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"dc.year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"dc.fakt_trade_name": filter.FaktTradeMethod})
	}

	if !filter.SearchText.IsEmpty() {
		var searchConditions squirrel.And
		if filter.SearchText.Customer != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"dc.customer_bin": filter.SearchText.Customer + "%"},
			)
		}
		if filter.SearchText.Supplier != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"dc.supplier_bin": filter.SearchText.Supplier + "%"},
			)
		}
		if filter.SearchText.ID != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"CAST(dc.id AS TEXT)": filter.SearchText.ID + "%"},
			)
		}
		if len(searchConditions) > 0 {
			queryBuilder = queryBuilder.Where(searchConditions)
		}
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}
