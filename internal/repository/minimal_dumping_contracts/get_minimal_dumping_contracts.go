package minimal_dumping_contracts

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetMinimalDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.MinimalDumpingContract, error) {
	const op = "Repository.GetMinimalDumpingContracts"

	queryBuilder := r.sb.Select(
		"mdc.id",
		"mdc.dumping_percentage",
		"mdc.total_planned_sum",
		"mdc.total_contract_sum",
		"mdc.fakt_trade_name",
		"mdc.customer_bin",
		"mdc.supplier_bin",
		"mdc.region_id",
		"mdc.year",
		"mdc.status",
		"mdc.reason",
		"mdc.assigned_to",
		"u.name AS assigned_to_name",
		"mdc.created_at",
		"c.crdate::text AS last_contract_date",
		"COALESCE(customer.name_ru, '') AS customer_name",
		"COALESCE(supplier.name_ru, '') AS supplier_name",
	).From("minimal_dumping_contracts mdc").
		LeftJoin("contracts c ON c.id = mdc.id").
		LeftJoin("company customer ON customer.bin = mdc.customer_bin").
		LeftJoin("company supplier ON supplier.bin = mdc.supplier_bin").
		LeftJoin("users u ON mdc.assigned_to = u.username")

	queryBuilder = r.applyFilters(queryBuilder, filter)

	if !filter.IsFetchAll {
		queryBuilder = r.applyPagination(queryBuilder, filter)
	}

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to build SQL: %w", op, err)
	}

	logger.Debug(ctx, "Executing GetMinimalDumpingContracts query",
		logger.WithString("query", query))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			logger.Warn(ctx, "Query context was canceled")
			return nil, errors.New("request was canceled")
		}
		logger.Error(ctx, "Failed to execute query", logger.WithError(err))
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	defer rows.Close()

	return r.scanContracts(rows)
}

func (r *Repository) applyFilters(
	qb squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
) squirrel.SelectBuilder {
	// Apply status filtering:
	// - If Status > 0, filter by specific status
	// - If Status == 0 (UNSPECIFIED), show all statuses (no filter)
	if filter.Status > 0 {
		qb = qb.Where(squirrel.Eq{"mdc.status": filter.Status})
	}

	if filter.Year != 0 {
		qb = qb.Where(squirrel.Eq{"mdc.year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		qb = qb.Where("LOWER(mdc.fakt_trade_name) = LOWER(?)", filter.FaktTradeMethod)
	}

	if len(filter.Regions) > 0 {
		qb = qb.Where(squirrel.Eq{"mdc.region_id": filter.Regions})
	}

	if !filter.SearchText.IsEmpty() {
		var searchConditions squirrel.And
		if filter.SearchText.Customer != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"mdc.customer_bin": filter.SearchText.Customer + "%"},
			)
		}
		if filter.SearchText.Supplier != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"mdc.supplier_bin": filter.SearchText.Supplier + "%"},
			)
		}
		if filter.SearchText.ID != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"CAST(mdc.id AS TEXT)": filter.SearchText.ID + "%"},
			)
		}
		if len(searchConditions) > 0 {
			qb = qb.Where(searchConditions)
		}
	}

	return qb
}

func (r *Repository) applyPagination(
	qb squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
) squirrel.SelectBuilder {
	if len(filter.SortCriteria) > 0 {
		for _, criterion := range filter.SortCriteria {
			qb = qb.OrderBy(criterion)
		}
	} else {
		qb = qb.OrderBy("mdc.id ASC")
	}

	if filter.Limit > 0 {
		qb = qb.Limit(uint64(filter.Limit))
	}
	if filter.Offset > 0 {
		qb = qb.Offset(uint64(filter.Offset))
	}

	return qb
}

func (r *Repository) scanContracts(
	rows interface {
		Next() bool
		Scan(...any) error
		Err() error
	},
) ([]analysis.MinimalDumpingContract, error) {
	var contracts []analysis.MinimalDumpingContract
	for rows.Next() {
		var contract analysis.MinimalDumpingContract
		var customerName, supplierName string
		var reason *string

		scanErr := rows.Scan(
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
			&reason,
			&contract.AssignedTo,
			&contract.AssignedToName,
			&contract.CreatedAt,
			&contract.LastContractDate,
			&customerName,
			&supplierName,
		)
		if scanErr != nil {
			return nil, fmt.Errorf("failed to scan row: %w", scanErr)
		}

		// Handle nullable reason field
		if reason != nil {
			contract.Reason = *reason
		}

		contract.Customer = company.Company{
			BIN:    contract.CustomerBIN,
			NameRu: customerName,
		}
		contract.Supplier = company.Company{
			BIN:    contract.SupplierBIN,
			NameRu: supplierName,
		}

		contracts = append(contracts, contract)
	}

	if err := rows.Err(); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, errors.New("request was canceled")
		}
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return contracts, nil
}

func (r *Repository) GetTotalMinimalDumpingContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "Repository.GetTotalMinimalDumpingContractsCount"

	queryBuilder := r.sb.Select("COUNT(*)").From("minimal_dumping_contracts mdc")

	// Apply status filtering (same logic as GetMinimalDumpingContracts)
	if filter.Status > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"mdc.status": filter.Status})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"mdc.year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(
			"LOWER(mdc.fakt_trade_name) = LOWER(?)",
			filter.FaktTradeMethod,
		)
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"mdc.region_id": filter.Regions})
	}

	if !filter.SearchText.IsEmpty() {
		var searchConditions squirrel.And
		if filter.SearchText.Customer != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"mdc.customer_bin": filter.SearchText.Customer + "%"},
			)
		}
		if filter.SearchText.Supplier != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"mdc.supplier_bin": filter.SearchText.Supplier + "%"},
			)
		}
		if filter.SearchText.ID != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"CAST(mdc.id AS TEXT)": filter.SearchText.ID + "%"},
			)
		}
		if len(searchConditions) > 0 {
			queryBuilder = queryBuilder.Where(searchConditions)
		}
	}

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: failed to build SQL: %w", op, err)
	}

	var count int64
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			logger.Warn(ctx, "Count query context was canceled")
			return 0, errors.New("request was canceled")
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		logger.Error(ctx, "Failed to get total count", logger.WithError(err))
		return 0, fmt.Errorf("%s: failed to get total count: %w", op, err)
	}

	return count, nil
}

// queryDistinctValues executes a query and returns the results as a slice of type T.
func queryDistinctValues[T any](
	ctx context.Context,
	r *Repository,
	query, operation string,
) ([]T, error) {
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			logger.Warn(ctx, operation+" query context was canceled")
			return nil, errors.New("request was canceled")
		}
		logger.Error(ctx, "Failed to execute "+operation, logger.WithError(err))
		return nil, fmt.Errorf("failed to execute %s: %w", operation, err)
	}
	defer rows.Close()

	var results []T
	for rows.Next() {
		var value T
		if scanErr := rows.Scan(&value); scanErr != nil {
			return nil, fmt.Errorf("failed to scan %s: %w", operation, scanErr)
		}
		results = append(results, value)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return results, nil
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	query := "SELECT DISTINCT year FROM minimal_dumping_contracts ORDER BY year DESC"
	return queryDistinctValues[int32](ctx, r, query, "get available years")
}

func (r *Repository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	query := "SELECT DISTINCT fakt_trade_name FROM minimal_dumping_contracts ORDER BY fakt_trade_name"
	return queryDistinctValues[string](ctx, r, query, "get available fakt trade methods")
}
