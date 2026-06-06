package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

// Step 1: Insert base pair data by year (count and region only).
const insertBasePairDataByYear = `
	INSERT INTO partnerships.partnership_intensity_years (
		customer_bin, supplier_bin, count, supplier_percentage, customer_percentage, hidden, region_id, year, status
	)
	SELECT
		customer_bin,
		supplier_bin,
		COUNT(*),
		0,
		0,
		false,
		MODE() WITHIN GROUP (ORDER BY region_id),
		fin_year,
		1
	FROM contracts
	WHERE id = root_id
		AND parent_id = 0
		AND ref_contract_year_type_id = 1
		AND ref_contract_type_id = 1
		AND customer_bin IS NOT NULL
		AND supplier_bin IS NOT NULL
		AND fin_year >= 2016
	GROUP BY customer_bin, supplier_bin, fin_year
	ON CONFLICT (customer_bin, supplier_bin, year) DO UPDATE SET
		count = EXCLUDED.count,
		region_id = EXCLUDED.region_id
`

// Step 2: Update supplier_percentage for year > 0.
const updateSupplierPercentageByYear = `
	WITH supplier_totals AS (
		SELECT supplier_bin, year, SUM(count) AS total
		FROM partnerships.partnership_intensity_years
		WHERE year > 0
		GROUP BY supplier_bin, year
	)
	UPDATE partnerships.partnership_intensity_years csp
	SET supplier_percentage = csp.count * 1.0 / st.total
	FROM supplier_totals st
	WHERE csp.supplier_bin = st.supplier_bin AND csp.year = st.year AND csp.year > 0
`

// Step 3: Update customer_percentage for year > 0.
const updateCustomerPercentageByYear = `
	WITH customer_totals AS (
		SELECT customer_bin, year, SUM(count) AS total
		FROM partnerships.partnership_intensity_years
		WHERE year > 0
		GROUP BY customer_bin, year
	)
	UPDATE partnerships.partnership_intensity_years csp
	SET customer_percentage = csp.count * 1.0 / ct.total
	FROM customer_totals ct
	WHERE csp.customer_bin = ct.customer_bin AND csp.year = ct.year AND csp.year > 0
`

// Step 4: Update hidden flag for year > 0.
const updateHiddenByYear = `
	UPDATE partnerships.partnership_intensity_years
	SET hidden = (count < $1 OR (supplier_percentage < $2 AND customer_percentage < $2))
	WHERE year > 0
`

// Step 5: Insert all-time data (year=0) from aggregated per-year data.
const insertAllTimeData = `
	INSERT INTO partnerships.partnership_intensity_years (
		customer_bin, supplier_bin, count, supplier_percentage, customer_percentage, hidden, region_id, year, status
	)
	SELECT
		customer_bin,
		supplier_bin,
		SUM(count),
		0,
		0,
		false,
		MODE() WITHIN GROUP (ORDER BY region_id),
		0,
		1
	FROM partnerships.partnership_intensity_years
	WHERE year > 0
	GROUP BY customer_bin, supplier_bin
	ON CONFLICT (customer_bin, supplier_bin, year) DO UPDATE SET
		count = EXCLUDED.count,
		region_id = EXCLUDED.region_id
`

// Step 6: Update percentages for year=0.
const updatePercentagesAllTime = `
	WITH supplier_totals AS (
		SELECT supplier_bin, SUM(count) AS total
		FROM partnerships.partnership_intensity_years
		WHERE year = 0
		GROUP BY supplier_bin
	),
	customer_totals AS (
		SELECT customer_bin, SUM(count) AS total
		FROM partnerships.partnership_intensity_years
		WHERE year = 0
		GROUP BY customer_bin
	)
	UPDATE partnerships.partnership_intensity_years csp
	SET
		supplier_percentage = csp.count * 1.0 / st.total,
		customer_percentage = csp.count * 1.0 / ct.total
	FROM supplier_totals st, customer_totals ct
	WHERE csp.supplier_bin = st.supplier_bin
		AND csp.customer_bin = ct.customer_bin
		AND csp.year = 0
`

// Step 7: Update hidden flag for year=0.
const updateHiddenAllTime = `
	UPDATE partnerships.partnership_intensity_years
	SET hidden = (count < $1 OR (supplier_percentage < $2 AND customer_percentage < $2))
	WHERE year = 0
`

// ProcessContractsForPairs aggregates contract data into customer-supplier pairs.
// It processes both by-year data and all-time aggregated data (year=0).
// Uses a multi-step approach for better performance with large datasets.
func (r *Repository) ProcessContractsForPairs(
	ctx context.Context,
	threshold float64,
	minCount int,
) error {
	const op = "repository.Repository.ProcessContractsForPairs"

	start := time.Now()

	// Step 1: Insert base pair data by year
	_, err := r.pool.Exec(ctx, insertBasePairDataByYear)
	if err != nil {
		return fmt.Errorf("%s: failed to insert base pair data by year: %w", op, err)
	}
	logger.Info(ctx, "Inserted base pair data by year",
		"op", op,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	// Step 2: Update supplier_percentage
	stepStart := time.Now()
	_, err = r.pool.Exec(ctx, updateSupplierPercentageByYear)
	if err != nil {
		return fmt.Errorf("%s: failed to update supplier percentage: %w", op, err)
	}
	logger.Info(ctx, "Updated supplier percentages",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	// Step 3: Update customer_percentage
	stepStart = time.Now()
	_, err = r.pool.Exec(ctx, updateCustomerPercentageByYear)
	if err != nil {
		return fmt.Errorf("%s: failed to update customer percentage: %w", op, err)
	}
	logger.Info(ctx, "Updated customer percentages",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	// Step 4: Update hidden flag for year > 0.
	stepStart = time.Now()
	_, err = r.pool.Exec(ctx, updateHiddenByYear, minCount, threshold)
	if err != nil {
		return fmt.Errorf("%s: failed to update hidden flag by year: %w", op, err)
	}
	logger.Info(ctx, "Updated hidden flags by year",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	byYearDuration := time.Since(start)
	logger.Info(ctx, "Processed customer supplier pairs by year",
		"op", op,
		"threshold", threshold,
		"min_count", minCount,
		"duration_ms", byYearDuration.Milliseconds(),
	)

	// Step 5: Insert all-time data (year=0)
	startAllTime := time.Now()
	_, err = r.pool.Exec(ctx, insertAllTimeData)
	if err != nil {
		return fmt.Errorf("%s: failed to insert all-time data: %w", op, err)
	}
	logger.Info(ctx, "Inserted all-time pair data",
		"op", op,
		"duration_ms", time.Since(startAllTime).Milliseconds(),
	)

	// Step 6: Update percentages for year=0.
	stepStart = time.Now()
	_, err = r.pool.Exec(ctx, updatePercentagesAllTime)
	if err != nil {
		return fmt.Errorf("%s: failed to update all-time percentages: %w", op, err)
	}
	logger.Info(ctx, "Updated all-time percentages",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	// Step 7: Update hidden flag for year=0
	stepStart = time.Now()
	_, err = r.pool.Exec(ctx, updateHiddenAllTime, minCount, threshold)
	if err != nil {
		return fmt.Errorf("%s: failed to update all-time hidden flag: %w", op, err)
	}
	logger.Info(ctx, "Updated all-time hidden flags",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	logger.Info(ctx, "Processed customer supplier pairs all time",
		"op", op,
		"threshold", threshold,
		"min_count", minCount,
		"duration_ms", time.Since(startAllTime).Milliseconds(),
	)

	logger.Info(ctx, "Completed customer supplier pairs processing",
		"op", op,
		"total_duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
