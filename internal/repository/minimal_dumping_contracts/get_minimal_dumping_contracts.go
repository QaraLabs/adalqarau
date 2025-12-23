package minimal_dumping_contracts

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetMinimalDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.MinimalDumpingContract, error) {
	query, args := r.buildQuery(filter)

	logger.Debug(ctx, "Executing GetMinimalDumpingContracts query",
		logger.WithString("query", query))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			logger.Warn(ctx, "Query context was canceled")
			return nil, errors.New("request was canceled")
		}
		logger.Error(ctx, "Failed to execute query", logger.WithError(err))
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	return r.scanContracts(rows)
}

func (r *Repository) buildQuery(filter export.GetIndicatorFilter) (string, []any) {
	whereClause, args := r.buildWhereClause(filter)
	orderClause := r.buildOrderClause(filter)
	limitClause, offsetClause, paginationArgs := r.buildPaginationClauses(filter, len(args))

	args = append(args, paginationArgs...)

	return fmt.Sprintf(`
		SELECT
			mdc.id,
			mdc.dumping_percentage,
			mdc.total_planned_sum,
			mdc.total_contract_sum,
			mdc.fakt_trade_name,
			mdc.customer_bin,
			mdc.supplier_bin,
			mdc.region_id,
			mdc.year,
			mdc.status,
			mdc.reason,
			mdc.created_at,
			c.crdate::text AS last_contract_date,
			COALESCE(customer.name_ru, '') AS customer_name,
			COALESCE(supplier.name_ru, '') AS supplier_name
		FROM minimal_dumping_contracts mdc
		LEFT JOIN contracts c ON c.id = mdc.id
		LEFT JOIN company customer ON customer.bin = mdc.customer_bin
		LEFT JOIN company supplier ON supplier.bin = mdc.supplier_bin
		%s
		%s
		%s %s
	`, whereClause, orderClause, limitClause, offsetClause), args
}

func (r *Repository) buildWhereClause(filter export.GetIndicatorFilter) (string, []any) {
	var whereClauses []string
	var args []any
	argCounter := 1

	// Apply status filtering:
	// - If Status > 0, filter by specific status
	// - If Status == 0 and Hidden == false, default to IN_REVIEW (backward compatible)
	// - If Hidden == true, show all (for exports)
	if filter.Status > 0 {
		whereClauses = append(whereClauses, fmt.Sprintf("mdc.status = $%d", argCounter))
		args = append(args, filter.Status)
		argCounter++
	} else if !filter.Hidden {
		whereClauses = append(whereClauses, fmt.Sprintf("mdc.status = $%d", argCounter))
		args = append(args, 1) // 1 = InReview
		argCounter++
	}

	if filter.Year != 0 {
		whereClauses = append(whereClauses, fmt.Sprintf("mdc.year = $%d", argCounter))
		args = append(args, filter.Year)
		argCounter++
	}

	if filter.FaktTradeMethod != "" {
		whereClauses = append(
			whereClauses,
			fmt.Sprintf("LOWER(mdc.fakt_trade_name) = LOWER($%d)", argCounter),
		)
		args = append(args, filter.FaktTradeMethod)
		argCounter++
	}

	if len(filter.Regions) > 0 {
		placeholders := make([]string, len(filter.Regions))
		for i, regionID := range filter.Regions {
			placeholders[i] = fmt.Sprintf("$%d", argCounter)
			args = append(args, regionID)
			argCounter++
		}
		whereClauses = append(
			whereClauses,
			fmt.Sprintf("mdc.region_id IN (%s)", strings.Join(placeholders, ",")),
		)
	}

	if !filter.SearchText.IsEmpty() {
		whereClauses = append(whereClauses, fmt.Sprintf("mdc.customer_bin ILIKE $%d", argCounter))
		args = append(args, filter.SearchText.Customer+"%")
		argCounter++

		whereClauses = append(whereClauses, fmt.Sprintf("mdc.supplier_bin ILIKE $%d", argCounter))
		args = append(args, filter.SearchText.Supplier+"%")
		argCounter++

		whereClauses = append(
			whereClauses,
			fmt.Sprintf("CAST(mdc.id AS TEXT) ILIKE $%d", argCounter),
		)
		args = append(args, filter.SearchText.ID+"%")
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	return whereClause, args
}

func (r *Repository) buildOrderClause(filter export.GetIndicatorFilter) string {
	if len(filter.SortCriteria) > 0 {
		return "ORDER BY " + strings.Join(filter.SortCriteria, ", ")
	}
	return "ORDER BY mdc.id ASC"
}

func (r *Repository) buildPaginationClauses(
	filter export.GetIndicatorFilter,
	argsCount int,
) (string, string, []any) {
	var paginationArgs []any
	limitClause := ""
	offsetClause := ""
	argCounter := argsCount + 1

	if filter.Limit > 0 {
		limitClause = fmt.Sprintf("LIMIT $%d", argCounter)
		paginationArgs = append(paginationArgs, filter.Limit)
		argCounter++
	}

	if filter.Offset > 0 {
		offsetClause = fmt.Sprintf("OFFSET $%d", argCounter)
		paginationArgs = append(paginationArgs, filter.Offset)
	}

	return limitClause, offsetClause, paginationArgs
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
	var whereClauses []string
	var args []any
	argCounter := 1

	// Apply status filtering (same logic as GetMinimalDumpingContracts)
	if filter.Status > 0 {
		whereClauses = append(whereClauses, fmt.Sprintf("status = $%d", argCounter))
		args = append(args, filter.Status)
		argCounter++
	} else if !filter.Hidden {
		whereClauses = append(whereClauses, fmt.Sprintf("status = $%d", argCounter))
		args = append(args, 1) // 1 = InReview
		argCounter++
	}

	if filter.Year != 0 {
		whereClauses = append(whereClauses, fmt.Sprintf("year = $%d", argCounter))
		args = append(args, filter.Year)
		argCounter++
	}

	if filter.FaktTradeMethod != "" {
		whereClauses = append(
			whereClauses,
			fmt.Sprintf("LOWER(fakt_trade_name) = LOWER($%d)", argCounter),
		)
		args = append(args, filter.FaktTradeMethod)
		argCounter++
	}

	if len(filter.Regions) > 0 {
		placeholders := make([]string, len(filter.Regions))
		for i, regionID := range filter.Regions {
			placeholders[i] = fmt.Sprintf("$%d", argCounter)
			args = append(args, regionID)
			argCounter++
		}
		whereClauses = append(
			whereClauses,
			fmt.Sprintf("region_id IN (%s)", strings.Join(placeholders, ",")),
		)
	}

	if !filter.SearchText.IsEmpty() {
		whereClauses = append(whereClauses, fmt.Sprintf("customer_bin ILIKE $%d", argCounter))
		args = append(args, filter.SearchText.Customer+"%")
		argCounter++

		whereClauses = append(whereClauses, fmt.Sprintf("supplier_bin ILIKE $%d", argCounter))
		args = append(args, filter.SearchText.Supplier+"%")
		argCounter++

		whereClauses = append(whereClauses, fmt.Sprintf("CAST(id AS TEXT) ILIKE $%d", argCounter))
		args = append(args, filter.SearchText.ID+"%")
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	query := fmt.Sprintf("SELECT COUNT(*) FROM minimal_dumping_contracts %s", whereClause)

	var count int64
	err := r.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			logger.Warn(ctx, "Count query context was canceled")
			return 0, errors.New("request was canceled")
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		logger.Error(ctx, "Failed to get total count", logger.WithError(err))
		return 0, fmt.Errorf("failed to get total count: %w", err)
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
