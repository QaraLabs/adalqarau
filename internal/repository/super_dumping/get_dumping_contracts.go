package super_dumping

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
	).From("indicators.super_dumping dc").
		LeftJoin("contracts c ON dc.id = c.id").
		LeftJoin("users u ON dc.assigned_to = u.username")

	queryBuilder = r.applyFilters(queryBuilder, filter, "dc.")
	queryBuilder = r.applySearchAndPagination(queryBuilder, filter)

	contracts, err := r.fetchDumpingContracts(ctx, queryBuilder)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return contracts, nil
}

func (r *Repository) applyFilters(
	qb squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
	prefix string,
) squirrel.SelectBuilder {
	qb = qb.Where(squirrel.Eq{prefix + "hidden": false})
	if filter.Status > 0 {
		qb = qb.Where(squirrel.Eq{prefix + "status": filter.Status})
	}
	if len(filter.Regions) > 0 {
		qb = qb.Where(squirrel.Eq{prefix + "region_id": filter.Regions})
	}
	if filter.Year != 0 {
		qb = qb.Where(squirrel.Eq{prefix + "year": filter.Year})
	}
	if filter.FaktTradeMethod != "" {
		qb = qb.Where(squirrel.Eq{prefix + "fakt_trade_name": filter.FaktTradeMethod})
	}
	return qb
}

func (r *Repository) applySearchAndPagination(
	qb squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
) squirrel.SelectBuilder {
	searchConditions := r.buildSearchConditions(filter.SearchText, "dc.")
	if len(searchConditions) > 0 {
		qb = qb.Where(searchConditions)
	}

	if filter.IsFetchAll {
		return qb
	}

	if len(filter.SortCriteria) > 0 {
		for _, criterion := range filter.SortCriteria {
			qb = qb.OrderBy(criterion)
		}
	} else {
		qb = qb.OrderBy("dc.id DESC")
	}

	return qb.Limit(uint64(filter.Limit)).Offset(uint64(filter.Offset))
}

func (r *Repository) buildSearchConditions(
	searchText export.SortOption,
	prefix string,
) squirrel.And {
	if searchText.IsEmpty() {
		return nil
	}

	var conditions squirrel.And
	if searchText.Customer != "" {
		conditions = append(conditions,
			squirrel.ILike{prefix + "customer_bin": searchText.Customer + "%"})
	}
	if searchText.Supplier != "" {
		conditions = append(conditions,
			squirrel.ILike{prefix + "supplier_bin": searchText.Supplier + "%"})
	}
	if searchText.ID != "" {
		conditions = append(conditions,
			squirrel.Expr(fmt.Sprintf("CAST(%sid AS TEXT) ILIKE ?", prefix), searchText.ID+"%"))
	}
	return conditions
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

	const query = "SELECT DISTINCT year FROM indicators.super_dumping WHERE hidden = false ORDER BY year ASC"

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

	const query = "SELECT DISTINCT fakt_trade_name FROM indicators.super_dumping WHERE hidden = false AND fakt_trade_name != '' ORDER BY fakt_trade_name ASC"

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
	queryBuilder := squirrel.Select("COUNT(*)").From("indicators.super_dumping AS dc")
	queryBuilder = r.applyFilters(queryBuilder, filter, "dc.")

	searchConditions := r.buildSearchConditions(filter.SearchText, "dc.")
	if len(searchConditions) > 0 {
		queryBuilder = queryBuilder.Where(searchConditions)
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}
