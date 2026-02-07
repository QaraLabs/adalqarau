package repository

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca/src/backend/internal/model/analysis"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"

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
		From("indicators.accelerated_payments pc").
		LeftJoin("contracts c ON pc.id = c.id").
		LeftJoin("users u ON pc.assigned_to = u.username")

	queryBuilder = r.applyFilters(queryBuilder, filter, "pc.")
	queryBuilder = r.applySearchAndPagination(queryBuilder, filter)

	contracts, err := r.fetchProblematicContracts(ctx, queryBuilder)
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
	if filter.IsFetchAll {
		return qb
	}

	searchConditions := r.buildSearchConditions(filter.SearchText, "pc.")
	if len(searchConditions) > 0 {
		qb = qb.Where(searchConditions)
	}

	for _, criterion := range filter.SortCriteria {
		qb = qb.OrderBy(criterion)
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

	const query = "SELECT DISTINCT year FROM indicators.accelerated_payments WHERE hidden = false"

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

	const query = "SELECT DISTINCT fakt_trade_name FROM indicators.accelerated_payments WHERE hidden = false AND fakt_trade_name != ''"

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
	queryBuilder := squirrel.Select("COUNT(*)").From("indicators.accelerated_payments AS pc")
	queryBuilder = r.applyFilters(queryBuilder, filter, "pc.")

	searchConditions := r.buildSearchConditions(filter.SearchText, "pc.")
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
