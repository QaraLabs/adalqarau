package contract_fragmentation

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/Masterminds/squirrel"
)

//nolint:funlen // Multiple columns and scan fields make function longer
func (r *Repository) GetContractFragmentations(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, error) {
	const op = "Repository.GetContractFragmentations"

	queryBuilder := r.sb.Select(
		"cf.id",
		"cf.customer_bin",
		"cf.supplier_bin",
		"cf.ref_enstru_code",
		`COALESCE((
			SELECT CASE
				WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
				THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
				WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL
				THEN TRIM(cp.desc_ru)
				WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
				THEN TRIM(cp.extra_desc_ru)
				ELSE NULL
			END
			FROM contract_plans cp
			WHERE cp.ref_enstru_code = cf.ref_enstru_code
				AND (NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL OR NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL)
			ORDER BY LENGTH(COALESCE(TRIM(cp.desc_ru), '') || COALESCE(TRIM(cp.extra_desc_ru), '')) DESC
			LIMIT 1
		), cf.ref_enstru_name) AS ref_enstru_name`,
		"cf.fakt_trade_name",
		"cf.region_id",
		"cf.year",
		"cf.month_start",
		"cf.month_end",
		"cf.total_sum",
		"cf.avg_month_sum",
		"cf.months_count",
		"cf.contract_count",
		"cf.month_sums",
		"cf.status",
		"cf.reason",
		"cf.assigned_to",
		"cf.assigned_at",
		"u.name AS assigned_to_name",
	).From("indicators.contract_fragmentation AS cf").
		LeftJoin("users AS u ON cf.assigned_to = u.username")

	queryBuilder = r.applyFilters(queryBuilder, filter, "cf.")
	queryBuilder = r.applyPagination(queryBuilder, filter)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to build SQL: %w", op, err)
	}

	logger.Debug(ctx, "Executing GetContractFragmentations query",
		logger.WithString("query", query))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	defer rows.Close()

	var result []analysis.ContractFragmentation
	for rows.Next() {
		var item analysis.ContractFragmentation
		var status int
		var reason *string
		var assignedTo *string
		var assignedAt *time.Time
		var assignedToName *string
		var monthSumsRaw []byte
		var monthsCount int32
		var contractCount int32
		var refEnstruName *string

		scanErr := rows.Scan(
			&item.ID,
			&item.CustomerBIN,
			&item.SupplierBIN,
			&item.RefEnstruCode,
			&refEnstruName,
			&item.FaktTradeName,
			&item.RegionID,
			&item.Year,
			&item.MonthStart,
			&item.MonthEnd,
			&item.TotalSum,
			&item.AvgMonthSum,
			&monthsCount,
			&contractCount,
			&monthSumsRaw,
			&status,
			&reason,
			&assignedTo,
			&assignedAt,
			&assignedToName,
		)
		if scanErr != nil {
			return nil, fmt.Errorf("%s: failed to scan row: %w", op, scanErr)
		}

		item.RefEnstruName = refEnstruName
		item.MonthsCount = monthsCount
		item.ContractCount = contractCount
		item.Status = common.IndicatorStatus(status)
		item.Reason = reason
		item.AssignedTo = assignedTo
		item.AssignedAt = assignedAt
		item.AssignedToName = assignedToName

		item.MonthSums = parseMonthSums(monthSumsRaw)

		result = append(result, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows iteration: %w", op, err)
	}

	return result, nil
}

func (r *Repository) GetTotalContractFragmentationsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	queryBuilder := r.sb.Select("COUNT(*)").From("indicators.contract_fragmentation AS cf")
	queryBuilder = r.applyFilters(queryBuilder, filter, "cf.")

	searchConditions := r.buildSearchConditions(filter.SearchText, "cf.")
	if len(searchConditions) > 0 {
		queryBuilder = queryBuilder.Where(searchConditions)
	}

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	if err = r.pool.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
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
	if filter.TruCode != "" {
		qb = qb.Where(squirrel.ILike{prefix + "ref_enstru_code": filter.TruCode + "%"})
	}
	return qb
}

func (r *Repository) applyPagination(
	qb squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
) squirrel.SelectBuilder {
	if filter.IsFetchAll {
		return qb
	}

	searchConditions := r.buildSearchConditions(filter.SearchText, "cf.")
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

func parseMonthSums(monthSumsRaw []byte) map[int32]float64 {
	result := make(map[int32]float64)
	if len(monthSumsRaw) == 0 {
		return result
	}

	var raw map[string]float64
	if err := json.Unmarshal(monthSumsRaw, &raw); err != nil {
		return result
	}

	for key, value := range raw {
		month, err := strconv.Atoi(key)
		if err != nil {
			continue
		}
		result[int32(month)] = value
	}

	return result
}
