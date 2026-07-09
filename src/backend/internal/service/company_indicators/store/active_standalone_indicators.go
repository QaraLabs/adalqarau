package companyindicators

import (
	"context"
	"fmt"

	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

const activeStandaloneIndicatorCountsSQL = `
SELECT indicator, year, COUNT(*)::int
FROM (
	SELECT 'seasonal_year_end_spike' AS indicator, year
	FROM indicators.seasonal_year_end_spike
	WHERE status = $1 AND hidden = false AND (customer_bin = $2 OR supplier_bin = $2)
	UNION ALL
	SELECT 'duplicate_plan_costs' AS indicator, year
	FROM indicators.duplicate_plan_costs
	WHERE status = $1 AND hidden = false AND (customer_bin = $2 OR supplier_bin = $2)
	UNION ALL
	SELECT 'unit_quantity_anomalies' AS indicator, year
	FROM indicators.unit_quantity_anomalies
	WHERE status = $1 AND hidden = false AND (customer_bin = $2 OR supplier_bin = $2)
	UNION ALL
	SELECT 'pre_payment_sum_multiplier' AS indicator, year
	FROM indicators.pre_payment_sum_multiplier
	WHERE status = $1 AND hidden = false AND (customer_bin = $2 OR supplier_bin = $2)
) active_indicators
GROUP BY indicator, year
`

func (r *Repository) getActiveStandaloneIndicatorCounts(
	ctx context.Context,
	bin string,
) (companyIndicatorCountsRow, map[int32]companyIndicatorCountsRow, error) {
	const op = "company_indicators.Repository.getActiveStandaloneIndicatorCounts"

	rows, err := r.pool.Query(ctx, activeStandaloneIndicatorCountsSQL, int32(inReviewStatus), bin)
	if err != nil {
		return companyIndicatorCountsRow{}, nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	aggregate := companyIndicatorCountsRow{}
	yearly := make(map[int32]companyIndicatorCountsRow)
	for rows.Next() {
		var indicator string
		var year int32
		var count int32
		if scanErr := rows.Scan(&indicator, &year, &count); scanErr != nil {
			return companyIndicatorCountsRow{}, nil, fmt.Errorf("%s: scan: %w", op, scanErr)
		}

		addActiveStandaloneCount(&aggregate, indicator, count)
		row := yearly[year]
		row.Year = year
		addActiveStandaloneCount(&row, indicator, count)
		yearly[year] = row
	}
	if err = rows.Err(); err != nil {
		return companyIndicatorCountsRow{}, nil, fmt.Errorf("%s: rows: %w", op, err)
	}

	return aggregate, yearly, nil
}

func addActiveStandaloneCount(row *companyIndicatorCountsRow, indicator string, count int32) {
	switch indicator {
	case "seasonal_year_end_spike":
		row.SeasonalYearEndSpike += count
	case "duplicate_plan_costs":
		row.DuplicatePlanCosts += count
	case "unit_quantity_anomalies":
		row.UnitQuantityAnomalies += count
	case "pre_payment_sum_multiplier":
		row.PrePaymentMultiplier += count
	default:
		return
	}
	row.TotalCount += count
}

func (r *Repository) getSeasonalYearEndSpikeAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	return r.getActiveStandaloneAppearances(
		ctx,
		bin,
		year,
		limit,
		offset,
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		"indicators.seasonal_year_end_spike",
	)
}

func (r *Repository) getDuplicatePlanCostsAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	return r.getActiveStandaloneAppearances(
		ctx,
		bin,
		year,
		limit,
		offset,
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
		"indicators.duplicate_plan_costs",
	)
}

func (r *Repository) getUnitQuantityAnomaliesAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	return r.getActiveStandaloneAppearances(
		ctx,
		bin,
		year,
		limit,
		offset,
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
		"indicators.unit_quantity_anomalies",
	)
}

func (r *Repository) getPrePaymentSumMultiplierAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	return r.getActiveStandaloneAppearances(
		ctx,
		bin,
		year,
		limit,
		offset,
		pbshared.SortIndicator_SORT_INDICATOR_PRE_PAYMENT_SUM_MULTIPLIER,
		"indicators.pre_payment_sum_multiplier",
	)
}

func (r *Repository) getActiveStandaloneAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
	indicator pbshared.SortIndicator,
	table string,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getActiveStandaloneAppearances"

	query := fmt.Sprintf(`
SELECT
	id,
	customer_bin,
	supplier_bin,
	year,
	COALESCE(calculated_at::text, '') AS calculated_at
FROM %s
WHERE status = $1
	AND hidden = false
	AND (customer_bin = $2 OR supplier_bin = $2)
	AND year = $3
ORDER BY calculated_at DESC, id ASC
LIMIT NULLIF($4::bigint, 0)
OFFSET $5::bigint
`, table)

	rows, err := r.pool.Query(
		ctx,
		query,
		int32(inReviewStatus),
		bin,
		year,
		int64(limit),
		int64(offset),
	)
	if err != nil {
		return nil, fmt.Errorf("%s: query %s: %w", op, table, err)
	}
	defer rows.Close()

	appearances := make([]company_indicators.IndicatorAppearance, 0)
	for rows.Next() {
		var row activeStandaloneAppearanceRow
		if scanErr := rows.Scan(
			&row.id,
			&row.customerBin,
			&row.supplierBin,
			&row.year,
			&row.calculatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("%s: scan %s: %w", op, table, scanErr)
		}

		role, counterpartyBin := companyRoleAndCounterparty(
			bin,
			row.customerBin,
			row.supplierBin,
		)
		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID:              row.id,
			IndicatorType:   indicator,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            row.year,
			CreatedAt:       row.calculatedAt,
			Details:         nil,
		})
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows %s: %w", op, table, err)
	}

	return appearances, nil
}

type activeStandaloneAppearanceRow struct {
	id           int64
	customerBin  string
	supplierBin  string
	year         int32
	calculatedAt string
}
