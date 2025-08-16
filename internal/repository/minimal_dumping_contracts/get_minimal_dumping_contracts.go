package minimal_dumping_contracts

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/jackc/pgx/v5"
)

const (
	// DefaultQueryTimeout defines the timeout for main data queries.
	DefaultQueryTimeout = 30 * time.Second
	// CountQueryTimeout defines the timeout for count queries.
	CountQueryTimeout = 15 * time.Second
	// AvailabilityQueryTimeout defines the timeout for availability queries.
	AvailabilityQueryTimeout = 10 * time.Second
)

func (r *Repository) GetMinimalDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.MinimalDumpingContract, error) {
	// Check if context is already canceled before starting
	if err := ctx.Err(); err != nil {
		logger.Warn(ctx, "Context already canceled before query execution")
		return nil, errors.New("request was canceled")
	}

	// Add timeout to prevent long-running queries
	queryCtx, cancel := context.WithTimeout(ctx, DefaultQueryTimeout)
	defer cancel()

	query, args := r.buildQuery(filter)

	logger.Debug(ctx, "Executing GetMinimalDumpingContracts query",
		logger.WithString("query", query))

	rows, err := r.pool.Query(queryCtx, query, args...)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			logger.Warn(ctx, "Query context was canceled")
			return nil, errors.New("request was canceled")
		}
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Warn(ctx, "Query timeout exceeded")
			return nil, errors.New(
				"query timeout exceeded - please try refining your search criteria",
			)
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
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, errors.New("query timeout exceeded")
		}
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return contracts, nil
}

func (r *Repository) GetTotalMinimalDumpingContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	// Add timeout to prevent long-running count queries
	queryCtx, cancel := context.WithTimeout(ctx, CountQueryTimeout)
	defer cancel()
	var whereClauses []string
	var args []any
	argCounter := 1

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
	err := r.pool.QueryRow(queryCtx, query, args...).Scan(&count)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			logger.Warn(ctx, "Count query context was canceled")
			return 0, errors.New("request was canceled")
		}
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Warn(ctx, "Count query timeout exceeded")
			return 0, errors.New("count query timeout exceeded")
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		logger.Error(ctx, "Failed to get total count", logger.WithError(err))
		return 0, fmt.Errorf("failed to get total count: %w", err)
	}

	return count, nil
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	// Add timeout for availability queries
	queryCtx, cancel := context.WithTimeout(ctx, AvailabilityQueryTimeout)
	defer cancel()

	query := "SELECT DISTINCT year FROM minimal_dumping_contracts ORDER BY year DESC"

	rows, err := r.pool.Query(queryCtx, query)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			logger.Warn(ctx, "Years query context was canceled")
			return nil, errors.New("request was canceled")
		}
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Warn(ctx, "Years query timeout exceeded")
			return nil, errors.New("years query timeout exceeded")
		}
		logger.Error(ctx, "Failed to get available years", logger.WithError(err))
		return nil, fmt.Errorf("failed to get available years: %w", err)
	}
	defer rows.Close()

	var years []int32
	for rows.Next() {
		var year int32
		if scanErr := rows.Scan(&year); scanErr != nil {
			return nil, fmt.Errorf("failed to scan year: %w", scanErr)
		}
		years = append(years, year)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return years, nil
}

func (r *Repository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	// Add timeout for availability queries
	queryCtx, cancel := context.WithTimeout(ctx, AvailabilityQueryTimeout)
	defer cancel()

	query := "SELECT DISTINCT fakt_trade_name FROM minimal_dumping_contracts ORDER BY fakt_trade_name"

	rows, err := r.pool.Query(queryCtx, query)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			logger.Warn(ctx, "Fakt trade methods query context was canceled")
			return nil, errors.New("request was canceled")
		}
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Warn(ctx, "Fakt trade methods query timeout exceeded")
			return nil, errors.New("fakt trade methods query timeout exceeded")
		}
		logger.Error(ctx, "Failed to get available fakt trade methods", logger.WithError(err))
		return nil, fmt.Errorf("failed to get available fakt trade methods: %w", err)
	}
	defer rows.Close()

	var methods []string
	for rows.Next() {
		var method string
		if scanErr := rows.Scan(&method); scanErr != nil {
			return nil, fmt.Errorf("failed to scan fakt trade method: %w", scanErr)
		}
		methods = append(methods, method)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return methods, nil
}
