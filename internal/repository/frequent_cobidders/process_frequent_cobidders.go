package frequent_cobidders

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

// dataStartYear is the first year of available data (2016).
// Using constant here to avoid import cycle with serviceconfig.
const dataStartYear = 2016

// processFrequentCobiddersQueryByYear processes frequent cobidders by year.
const processFrequentCobiddersQueryByYear = `
	WITH tender_pairs AS (
		SELECT DISTINCT
			LEAST(tp1.supplier_bin, tp2.supplier_bin) AS bin1,
			GREATEST(tp1.supplier_bin, tp2.supplier_bin) AS bin2,
			c.trd_buy_id, c.region_id, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month
		FROM tender_participants tp1
		JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
			AND tp1.supplier_bin < tp2.supplier_bin
		JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
		WHERE c.fin_year >= 2016
	),
	supplier_totals AS (
		SELECT tp.supplier_bin, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month,
			COUNT(DISTINCT c.trd_buy_id) AS total_tenders
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin, c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
	),
	pair_stats AS (
		SELECT p.bin1, p.bin2, p.fin_year, p.month,
			MODE() WITHIN GROUP (ORDER BY p.region_id) AS region_id,
			COUNT(DISTINCT p.trd_buy_id) AS joint_count,
			st1.total_tenders AS bin1_total, st2.total_tenders AS bin2_total,
			ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
			ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct
		FROM tender_pairs p
		JOIN supplier_totals st1 ON st1.supplier_bin = p.bin1 AND st1.fin_year = p.fin_year AND st1.month = p.month
		JOIN supplier_totals st2 ON st2.supplier_bin = p.bin2 AND st2.fin_year = p.fin_year AND st2.month = p.month
		GROUP BY p.bin1, p.bin2, p.fin_year, p.month, st1.total_tenders, st2.total_tenders
		HAVING COUNT(DISTINCT p.trd_buy_id) >= 3
	),
	filtered_pairs AS (
		SELECT bin1, bin2, joint_count, bin1_total, bin2_total, bin1_pct, bin2_pct,
			GREATEST(bin1_pct, bin2_pct) AS max_pct, region_id, fin_year, month
		FROM pair_stats WHERE GREATEST(bin1_pct, bin2_pct) >= $1
	),
	hidden_updated AS (
		UPDATE partnerships.joint_bidders_2_years fc
		SET hidden = true, updated_at = CURRENT_TIMESTAMP
		WHERE NOT EXISTS (
			SELECT 1 FROM filtered_pairs fp
			WHERE fp.bin1 = fc.participant_bin_1
				AND fp.bin2 = fc.participant_bin_2 AND fp.fin_year = fc.year AND fp.month = fc.month
		) AND hidden = false
		RETURNING id
	),
	inserted AS (
		INSERT INTO partnerships.joint_bidders_2_years (
			participant_bin_1, participant_bin_2, joint_tender_count,
			participant_1_total, participant_2_total, participant_1_percentage,
			participant_2_percentage, max_percentage, region_id, year, month, status, hidden
		)
		SELECT bin1, bin2, joint_count, bin1_total, bin2_total,
			bin1_pct, bin2_pct, max_pct, region_id, fin_year, month, 1, false
		FROM filtered_pairs
		ON CONFLICT (participant_bin_1, participant_bin_2, year, month) DO UPDATE SET
			joint_tender_count = EXCLUDED.joint_tender_count,
			participant_1_total = EXCLUDED.participant_1_total,
			participant_2_total = EXCLUDED.participant_2_total,
			participant_1_percentage = EXCLUDED.participant_1_percentage,
			participant_2_percentage = EXCLUDED.participant_2_percentage,
			max_percentage = EXCLUDED.max_percentage,
			region_id = EXCLUDED.region_id,
			hidden = false,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	)
	SELECT (SELECT COUNT(*) FROM hidden_updated), (SELECT COUNT(*) FROM inserted)
`

// processFrequentCobiddersQueryAllTime processes frequent cobidders for all time (year=0).
const processFrequentCobiddersQueryAllTime = `
	WITH tender_pairs AS (
		SELECT DISTINCT
			LEAST(tp1.supplier_bin, tp2.supplier_bin) AS bin1,
			GREATEST(tp1.supplier_bin, tp2.supplier_bin) AS bin2,
			c.trd_buy_id, c.region_id
		FROM tender_participants tp1
		JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
			AND tp1.supplier_bin < tp2.supplier_bin
		JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
		WHERE c.fin_year >= 2016
	),
	supplier_totals AS (
		SELECT tp.supplier_bin,
			COUNT(DISTINCT c.trd_buy_id) AS total_tenders
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin
	),
	pair_stats AS (
		SELECT p.bin1, p.bin2,
			MODE() WITHIN GROUP (ORDER BY p.region_id) AS region_id,
			COUNT(DISTINCT p.trd_buy_id) AS joint_count,
			st1.total_tenders AS bin1_total, st2.total_tenders AS bin2_total,
			ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
			ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct
		FROM tender_pairs p
		JOIN supplier_totals st1 ON st1.supplier_bin = p.bin1
		JOIN supplier_totals st2 ON st2.supplier_bin = p.bin2
		GROUP BY p.bin1, p.bin2, st1.total_tenders, st2.total_tenders
		HAVING COUNT(DISTINCT p.trd_buy_id) >= 3
	),
	filtered_pairs AS (
		SELECT bin1, bin2, joint_count, bin1_total, bin2_total, bin1_pct, bin2_pct,
			GREATEST(bin1_pct, bin2_pct) AS max_pct, region_id,
			0 AS fin_year, 0 AS month
		FROM pair_stats WHERE GREATEST(bin1_pct, bin2_pct) >= $1
	),
	hidden_updated AS (
		UPDATE partnerships.joint_bidders_2_years fc
		SET hidden = true, updated_at = CURRENT_TIMESTAMP
		WHERE fc.year = 0 AND fc.month = 0 AND NOT EXISTS (
			SELECT 1 FROM filtered_pairs fp
			WHERE fp.bin1 = fc.participant_bin_1
				AND fp.bin2 = fc.participant_bin_2
		) AND hidden = false
		RETURNING id
	),
	inserted AS (
		INSERT INTO partnerships.joint_bidders_2_years (
			participant_bin_1, participant_bin_2, joint_tender_count,
			participant_1_total, participant_2_total, participant_1_percentage,
			participant_2_percentage, max_percentage, region_id, year, month, status, hidden
		)
		SELECT bin1, bin2, joint_count, bin1_total, bin2_total,
			bin1_pct, bin2_pct, max_pct, region_id, fin_year, month, 1, false
		FROM filtered_pairs
		ON CONFLICT (participant_bin_1, participant_bin_2, year, month) DO UPDATE SET
			joint_tender_count = EXCLUDED.joint_tender_count,
			participant_1_total = EXCLUDED.participant_1_total,
			participant_2_total = EXCLUDED.participant_2_total,
			participant_1_percentage = EXCLUDED.participant_1_percentage,
			participant_2_percentage = EXCLUDED.participant_2_percentage,
			max_percentage = EXCLUDED.max_percentage,
			region_id = EXCLUDED.region_id,
			hidden = false,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	)
	SELECT (SELECT COUNT(*) FROM hidden_updated), (SELECT COUNT(*) FROM inserted)
`

// processFrequentCobiddersWithQueries is a helper that processes frequent cobidders
// using the provided queries for by-year and all-time processing.
func (r *Repository) processFrequentCobiddersWithQueries(
	ctx context.Context,
	threshold float64,
	byYearQuery, allTimeQuery string,
	groupType string,
) error {
	start := time.Now()

	// Process by year
	var hiddenCountByYear, upsertedCountByYear int
	err := r.pool.QueryRow(ctx, byYearQuery, threshold).
		Scan(&hiddenCountByYear, &upsertedCountByYear)
	if err != nil {
		return fmt.Errorf("failed to process frequent cobidders %s by year: %w", groupType, err)
	}

	logger.Info(ctx, "Processed frequent cobidders "+groupType+" by year",
		"hidden", hiddenCountByYear,
		"upserted", upsertedCountByYear,
		"threshold", threshold,
		"start_year", dataStartYear,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	// Process all time (year=0)
	startAllTime := time.Now()
	var hiddenCountAllTime, upsertedCountAllTime int
	err = r.pool.QueryRow(ctx, allTimeQuery, threshold).
		Scan(&hiddenCountAllTime, &upsertedCountAllTime)
	if err != nil {
		return fmt.Errorf("failed to process frequent cobidders %s all time: %w", groupType, err)
	}

	logger.Info(ctx, "Processed frequent cobidders "+groupType+" all time",
		"hidden", hiddenCountAllTime,
		"upserted", upsertedCountAllTime,
		"threshold", threshold,
		"duration_ms", time.Since(startAllTime).Milliseconds(),
	)

	return nil
}

// ProcessFrequentCobidders identifies pairs of suppliers that frequently bid together.
// Data is processed from 2016 (dataStartYear) onwards.
// It processes both by-year data and all-time aggregated data (year=0).
func (r *Repository) ProcessFrequentCobidders(
	ctx context.Context,
	threshold float64,
) error {
	return r.processFrequentCobiddersWithQueries(
		ctx, threshold,
		processFrequentCobiddersQueryByYear,
		processFrequentCobiddersQueryAllTime,
		"pairs",
	)
}

// Multi-step queries for partnerships.joint_bidders_3_years (triples) processing.
// Breaking complex CTE into separate steps for better performance.

// Step 1: Insert base triple data by year (3 BINs, joint_count, region only).
// JOIN conditions ensure tp1 < tp2 < tp3 ordering.
const insertBaseTripleDataByYear = `
	INSERT INTO partnerships.joint_bidders_3_years (
		participant_bin_1, participant_bin_2, participant_bin_3,
		joint_tender_count, participant_1_total, participant_2_total, participant_3_total,
		participant_1_percentage, participant_2_percentage, participant_3_percentage,
		max_percentage, region_id, year, month, status, hidden
	)
	SELECT
		tp1.supplier_bin,
		tp2.supplier_bin,
		tp3.supplier_bin,
		COUNT(DISTINCT tp1.trd_buy_id),
		0, 0, 0,
		0, 0, 0,
		0,
		MODE() WITHIN GROUP (ORDER BY c.region_id),
		c.fin_year,
		COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0),
		1,
		false
	FROM tender_participants tp1
	JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id AND tp1.supplier_bin < tp2.supplier_bin
	JOIN tender_participants tp3 ON tp1.trd_buy_id = tp3.trd_buy_id AND tp2.supplier_bin < tp3.supplier_bin
	JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
	WHERE c.fin_year >= 2016
	GROUP BY tp1.supplier_bin, tp2.supplier_bin, tp3.supplier_bin,
		c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
	HAVING COUNT(DISTINCT tp1.trd_buy_id) >= 3
	ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, year, month)
	DO UPDATE SET
		joint_tender_count = EXCLUDED.joint_tender_count,
		region_id = EXCLUDED.region_id,
		updated_at = CURRENT_TIMESTAMP
`

// Step 2: Update participant totals and percentages for by-year data.
const updateTripleTotalsAndPercentagesByYear = `
	UPDATE partnerships.joint_bidders_3_years fc
	SET
		participant_1_total = COALESCE(st1.total, 0),
		participant_2_total = COALESCE(st2.total, 0),
		participant_3_total = COALESCE(st3.total, 0),
		participant_1_percentage = CASE WHEN COALESCE(st1.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st1.total * 100), 1) ELSE 0 END,
		participant_2_percentage = CASE WHEN COALESCE(st2.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st2.total * 100), 1) ELSE 0 END,
		participant_3_percentage = CASE WHEN COALESCE(st3.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st3.total * 100), 1) ELSE 0 END,
		updated_at = CURRENT_TIMESTAMP
	FROM (
		SELECT tp.supplier_bin, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month,
			COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin, c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
	) st1
	JOIN (
		SELECT tp.supplier_bin, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month,
			COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin, c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
	) st2 ON st1.fin_year = st2.fin_year AND st1.month = st2.month
	JOIN (
		SELECT tp.supplier_bin, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month,
			COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin, c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
	) st3 ON st1.fin_year = st3.fin_year AND st1.month = st3.month
	WHERE fc.year > 0
		AND st1.supplier_bin = fc.participant_bin_1 AND st1.fin_year = fc.year AND st1.month = fc.month
		AND st2.supplier_bin = fc.participant_bin_2 AND st2.fin_year = fc.year AND st2.month = fc.month
		AND st3.supplier_bin = fc.participant_bin_3 AND st3.fin_year = fc.year AND st3.month = fc.month
`

// Step 3: Update max_percentage for by-year data.
const updateTripleMaxPercentageByYear = `
	UPDATE partnerships.joint_bidders_3_years
	SET max_percentage = GREATEST(
		participant_1_percentage, participant_2_percentage, participant_3_percentage
	),
	updated_at = CURRENT_TIMESTAMP
	WHERE year > 0
`

// Step 4: Update hidden flag for by-year data based on threshold.
const updateTripleHiddenByYear = `
	UPDATE partnerships.joint_bidders_3_years
	SET hidden = (joint_tender_count < 3 OR max_percentage < $1),
		updated_at = CURRENT_TIMESTAMP
	WHERE year > 0
`

// Step 5: Insert base triple data for all-time (year=0).
// JOIN conditions ensure tp1 < tp2 < tp3 ordering.
const insertBaseTripleDataAllTime = `
	INSERT INTO partnerships.joint_bidders_3_years (
		participant_bin_1, participant_bin_2, participant_bin_3,
		joint_tender_count, participant_1_total, participant_2_total, participant_3_total,
		participant_1_percentage, participant_2_percentage, participant_3_percentage,
		max_percentage, region_id, year, month, status, hidden
	)
	SELECT
		tp1.supplier_bin,
		tp2.supplier_bin,
		tp3.supplier_bin,
		COUNT(DISTINCT tp1.trd_buy_id),
		0, 0, 0,
		0, 0, 0,
		0,
		MODE() WITHIN GROUP (ORDER BY c.region_id),
		0,
		0,
		1,
		false
	FROM tender_participants tp1
	JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id AND tp1.supplier_bin < tp2.supplier_bin
	JOIN tender_participants tp3 ON tp1.trd_buy_id = tp3.trd_buy_id AND tp2.supplier_bin < tp3.supplier_bin
	JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
	WHERE c.fin_year >= 2016
	GROUP BY tp1.supplier_bin, tp2.supplier_bin, tp3.supplier_bin
	HAVING COUNT(DISTINCT tp1.trd_buy_id) >= 3
	ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, year, month)
	DO UPDATE SET
		joint_tender_count = EXCLUDED.joint_tender_count,
		region_id = EXCLUDED.region_id,
		updated_at = CURRENT_TIMESTAMP
`

// Step 6: Update participant totals and percentages for all-time data.
const updateTripleTotalsAndPercentagesAllTime = `
	UPDATE partnerships.joint_bidders_3_years fc
	SET
		participant_1_total = COALESCE(st1.total, 0),
		participant_2_total = COALESCE(st2.total, 0),
		participant_3_total = COALESCE(st3.total, 0),
		participant_1_percentage = CASE WHEN COALESCE(st1.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st1.total * 100), 1) ELSE 0 END,
		participant_2_percentage = CASE WHEN COALESCE(st2.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st2.total * 100), 1) ELSE 0 END,
		participant_3_percentage = CASE WHEN COALESCE(st3.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st3.total * 100), 1) ELSE 0 END,
		updated_at = CURRENT_TIMESTAMP
	FROM (
		SELECT tp.supplier_bin, COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin
	) st1,
	(
		SELECT tp.supplier_bin, COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin
	) st2,
	(
		SELECT tp.supplier_bin, COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin
	) st3
	WHERE fc.year = 0
		AND st1.supplier_bin = fc.participant_bin_1
		AND st2.supplier_bin = fc.participant_bin_2
		AND st3.supplier_bin = fc.participant_bin_3
`

// Step 7: Update max_percentage for all-time data.
const updateTripleMaxPercentageAllTime = `
	UPDATE partnerships.joint_bidders_3_years
	SET max_percentage = GREATEST(
		participant_1_percentage, participant_2_percentage, participant_3_percentage
	),
	updated_at = CURRENT_TIMESTAMP
	WHERE year = 0
`

// Step 8: Update hidden flag for all-time data based on threshold.
const updateTripleHiddenAllTime = `
	UPDATE partnerships.joint_bidders_3_years
	SET hidden = (joint_tender_count < 3 OR max_percentage < $1),
		updated_at = CURRENT_TIMESTAMP
	WHERE year = 0
`

// ProcessFrequentCobidders3 identifies triples of suppliers that frequently bid together.
// Uses multi-step approach for better performance (avoids complex CTE timeouts).
// Data is processed from 2016 (dataStartYear) onwards.
// It processes both by-year data and all-time aggregated data (year=0).
//
//nolint:dupl // Similar structure to ProcessFrequentCobidders4, but uses different SQL queries.
func (r *Repository) ProcessFrequentCobidders3(
	ctx context.Context,
	threshold float64,
) error {
	start := time.Now()

	// Step 1: Insert base triple data by year.
	logger.Info(ctx, "Step 1: Inserting base triple data by year")
	if _, err := r.pool.Exec(ctx, insertBaseTripleDataByYear); err != nil {
		return fmt.Errorf("step 1 (insert base by year): %w", err)
	}
	logger.Info(ctx, "Step 1 completed", "duration_ms", time.Since(start).Milliseconds())

	// Step 2: Update totals and percentages for by-year data.
	step2Start := time.Now()
	logger.Info(ctx, "Step 2: Updating totals and percentages by year")
	if _, err := r.pool.Exec(ctx, updateTripleTotalsAndPercentagesByYear); err != nil {
		return fmt.Errorf("step 2 (update totals by year): %w", err)
	}
	logger.Info(ctx, "Step 2 completed", "duration_ms", time.Since(step2Start).Milliseconds())

	// Step 3: Update max_percentage for by-year data.
	step3Start := time.Now()
	logger.Info(ctx, "Step 3: Updating max percentage by year")
	if _, err := r.pool.Exec(ctx, updateTripleMaxPercentageByYear); err != nil {
		return fmt.Errorf("step 3 (update max pct by year): %w", err)
	}
	logger.Info(ctx, "Step 3 completed", "duration_ms", time.Since(step3Start).Milliseconds())

	// Step 4: Update hidden flag for by-year data.
	step4Start := time.Now()
	logger.Info(ctx, "Step 4: Updating hidden flag by year")
	if _, err := r.pool.Exec(ctx, updateTripleHiddenByYear, threshold); err != nil {
		return fmt.Errorf("step 4 (update hidden by year): %w", err)
	}
	logger.Info(ctx, "Step 4 completed", "duration_ms", time.Since(step4Start).Milliseconds())

	// Step 5: Insert base triple data for all-time.
	step5Start := time.Now()
	logger.Info(ctx, "Step 5: Inserting base triple data all-time")
	if _, err := r.pool.Exec(ctx, insertBaseTripleDataAllTime); err != nil {
		return fmt.Errorf("step 5 (insert base all-time): %w", err)
	}
	logger.Info(ctx, "Step 5 completed", "duration_ms", time.Since(step5Start).Milliseconds())

	// Step 6: Update totals and percentages for all-time data.
	step6Start := time.Now()
	logger.Info(ctx, "Step 6: Updating totals and percentages all-time")
	if _, err := r.pool.Exec(ctx, updateTripleTotalsAndPercentagesAllTime); err != nil {
		return fmt.Errorf("step 6 (update totals all-time): %w", err)
	}
	logger.Info(ctx, "Step 6 completed", "duration_ms", time.Since(step6Start).Milliseconds())

	// Step 7: Update max_percentage for all-time data.
	step7Start := time.Now()
	logger.Info(ctx, "Step 7: Updating max percentage all-time")
	if _, err := r.pool.Exec(ctx, updateTripleMaxPercentageAllTime); err != nil {
		return fmt.Errorf("step 7 (update max pct all-time): %w", err)
	}
	logger.Info(ctx, "Step 7 completed", "duration_ms", time.Since(step7Start).Milliseconds())

	// Step 8: Update hidden flag for all-time data.
	step8Start := time.Now()
	logger.Info(ctx, "Step 8: Updating hidden flag all-time")
	if _, err := r.pool.Exec(ctx, updateTripleHiddenAllTime, threshold); err != nil {
		return fmt.Errorf("step 8 (update hidden all-time): %w", err)
	}
	logger.Info(ctx, "Step 8 completed", "duration_ms", time.Since(step8Start).Milliseconds())

	logger.Info(ctx, "ProcessFrequentCobidders3 completed",
		"total_duration_ms", time.Since(start).Milliseconds(),
		"threshold", threshold,
	)

	return nil
}

// Multi-step queries for partnerships.joint_bidders_4_years (quadruples) processing.
// Breaking complex CTE into separate steps for better performance.

// Step 1: Insert base quad data by year (4 BINs, joint_count, region only).
// JOIN conditions ensure tp1 < tp2 < tp3 < tp4 ordering.
const insertBaseQuadDataByYear = `
	INSERT INTO partnerships.joint_bidders_4_years (
		participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4,
		joint_tender_count, participant_1_total, participant_2_total, participant_3_total, participant_4_total,
		participant_1_percentage, participant_2_percentage, participant_3_percentage, participant_4_percentage,
		max_percentage, region_id, year, month, status, hidden
	)
	SELECT
		tp1.supplier_bin,
		tp2.supplier_bin,
		tp3.supplier_bin,
		tp4.supplier_bin,
		COUNT(DISTINCT tp1.trd_buy_id),
		0, 0, 0, 0,
		0, 0, 0, 0,
		0,
		MODE() WITHIN GROUP (ORDER BY c.region_id),
		c.fin_year,
		COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0),
		1,
		false
	FROM tender_participants tp1
	JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id AND tp1.supplier_bin < tp2.supplier_bin
	JOIN tender_participants tp3 ON tp1.trd_buy_id = tp3.trd_buy_id AND tp2.supplier_bin < tp3.supplier_bin
	JOIN tender_participants tp4 ON tp1.trd_buy_id = tp4.trd_buy_id AND tp3.supplier_bin < tp4.supplier_bin
	JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
	WHERE c.fin_year >= 2016
	GROUP BY tp1.supplier_bin, tp2.supplier_bin, tp3.supplier_bin, tp4.supplier_bin,
		c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
	HAVING COUNT(DISTINCT tp1.trd_buy_id) >= 3
	ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year, month)
	DO UPDATE SET
		joint_tender_count = EXCLUDED.joint_tender_count,
		region_id = EXCLUDED.region_id,
		updated_at = CURRENT_TIMESTAMP
`

// Step 2: Update participant totals and percentages for by-year data.
const updateQuadTotalsAndPercentagesByYear = `
	UPDATE partnerships.joint_bidders_4_years fc
	SET
		participant_1_total = COALESCE(st1.total, 0),
		participant_2_total = COALESCE(st2.total, 0),
		participant_3_total = COALESCE(st3.total, 0),
		participant_4_total = COALESCE(st4.total, 0),
		participant_1_percentage = CASE WHEN COALESCE(st1.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st1.total * 100), 1) ELSE 0 END,
		participant_2_percentage = CASE WHEN COALESCE(st2.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st2.total * 100), 1) ELSE 0 END,
		participant_3_percentage = CASE WHEN COALESCE(st3.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st3.total * 100), 1) ELSE 0 END,
		participant_4_percentage = CASE WHEN COALESCE(st4.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st4.total * 100), 1) ELSE 0 END,
		updated_at = CURRENT_TIMESTAMP
	FROM (
		SELECT tp.supplier_bin, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month,
			COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin, c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
	) st1
	JOIN (
		SELECT tp.supplier_bin, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month,
			COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin, c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
	) st2 ON st1.fin_year = st2.fin_year AND st1.month = st2.month
	JOIN (
		SELECT tp.supplier_bin, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month,
			COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin, c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
	) st3 ON st1.fin_year = st3.fin_year AND st1.month = st3.month
	JOIN (
		SELECT tp.supplier_bin, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month,
			COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin, c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
	) st4 ON st1.fin_year = st4.fin_year AND st1.month = st4.month
	WHERE fc.year > 0
		AND st1.supplier_bin = fc.participant_bin_1 AND st1.fin_year = fc.year AND st1.month = fc.month
		AND st2.supplier_bin = fc.participant_bin_2 AND st2.fin_year = fc.year AND st2.month = fc.month
		AND st3.supplier_bin = fc.participant_bin_3 AND st3.fin_year = fc.year AND st3.month = fc.month
		AND st4.supplier_bin = fc.participant_bin_4 AND st4.fin_year = fc.year AND st4.month = fc.month
`

// Step 3: Update max_percentage for by-year data.
const updateQuadMaxPercentageByYear = `
	UPDATE partnerships.joint_bidders_4_years
	SET max_percentage = GREATEST(
		participant_1_percentage, participant_2_percentage,
		participant_3_percentage, participant_4_percentage
	),
	updated_at = CURRENT_TIMESTAMP
	WHERE year > 0
`

// Step 4: Update hidden flag for by-year data based on threshold.
const updateQuadHiddenByYear = `
	UPDATE partnerships.joint_bidders_4_years
	SET hidden = (joint_tender_count < 3 OR max_percentage < $1),
		updated_at = CURRENT_TIMESTAMP
	WHERE year > 0
`

// Step 5: Insert base quad data for all-time (year=0).
// JOIN conditions ensure tp1 < tp2 < tp3 < tp4 ordering.
const insertBaseQuadDataAllTime = `
	INSERT INTO partnerships.joint_bidders_4_years (
		participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4,
		joint_tender_count, participant_1_total, participant_2_total, participant_3_total, participant_4_total,
		participant_1_percentage, participant_2_percentage, participant_3_percentage, participant_4_percentage,
		max_percentage, region_id, year, month, status, hidden
	)
	SELECT
		tp1.supplier_bin,
		tp2.supplier_bin,
		tp3.supplier_bin,
		tp4.supplier_bin,
		COUNT(DISTINCT tp1.trd_buy_id),
		0, 0, 0, 0,
		0, 0, 0, 0,
		0,
		MODE() WITHIN GROUP (ORDER BY c.region_id),
		0,
		0,
		1,
		false
	FROM tender_participants tp1
	JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id AND tp1.supplier_bin < tp2.supplier_bin
	JOIN tender_participants tp3 ON tp1.trd_buy_id = tp3.trd_buy_id AND tp2.supplier_bin < tp3.supplier_bin
	JOIN tender_participants tp4 ON tp1.trd_buy_id = tp4.trd_buy_id AND tp3.supplier_bin < tp4.supplier_bin
	JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
	WHERE c.fin_year >= 2016
	GROUP BY tp1.supplier_bin, tp2.supplier_bin, tp3.supplier_bin, tp4.supplier_bin
	HAVING COUNT(DISTINCT tp1.trd_buy_id) >= 3
	ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year, month)
	DO UPDATE SET
		joint_tender_count = EXCLUDED.joint_tender_count,
		region_id = EXCLUDED.region_id,
		updated_at = CURRENT_TIMESTAMP
`

// Step 6: Update participant totals and percentages for all-time data.
const updateQuadTotalsAndPercentagesAllTime = `
	UPDATE partnerships.joint_bidders_4_years fc
	SET
		participant_1_total = COALESCE(st1.total, 0),
		participant_2_total = COALESCE(st2.total, 0),
		participant_3_total = COALESCE(st3.total, 0),
		participant_4_total = COALESCE(st4.total, 0),
		participant_1_percentage = CASE WHEN COALESCE(st1.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st1.total * 100), 1) ELSE 0 END,
		participant_2_percentage = CASE WHEN COALESCE(st2.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st2.total * 100), 1) ELSE 0 END,
		participant_3_percentage = CASE WHEN COALESCE(st3.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st3.total * 100), 1) ELSE 0 END,
		participant_4_percentage = CASE WHEN COALESCE(st4.total, 0) > 0
			THEN ROUND((fc.joint_tender_count::numeric / st4.total * 100), 1) ELSE 0 END,
		updated_at = CURRENT_TIMESTAMP
	FROM (
		SELECT tp.supplier_bin, COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin
	) st1,
	(
		SELECT tp.supplier_bin, COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin
	) st2,
	(
		SELECT tp.supplier_bin, COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin
	) st3,
	(
		SELECT tp.supplier_bin, COUNT(DISTINCT c.trd_buy_id) AS total
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin
	) st4
	WHERE fc.year = 0
		AND st1.supplier_bin = fc.participant_bin_1
		AND st2.supplier_bin = fc.participant_bin_2
		AND st3.supplier_bin = fc.participant_bin_3
		AND st4.supplier_bin = fc.participant_bin_4
`

// Step 7: Update max_percentage for all-time data.
const updateQuadMaxPercentageAllTime = `
	UPDATE partnerships.joint_bidders_4_years
	SET max_percentage = GREATEST(
		participant_1_percentage, participant_2_percentage,
		participant_3_percentage, participant_4_percentage
	),
	updated_at = CURRENT_TIMESTAMP
	WHERE year = 0
`

// Step 8: Update hidden flag for all-time data based on threshold.
const updateQuadHiddenAllTime = `
	UPDATE partnerships.joint_bidders_4_years
	SET hidden = (joint_tender_count < 3 OR max_percentage < $1),
		updated_at = CURRENT_TIMESTAMP
	WHERE year = 0
`

// ProcessFrequentCobidders4 identifies quadruples of suppliers that frequently bid together.
// Uses multi-step approach for better performance (avoids complex CTE timeouts).
// Data is processed from 2016 (dataStartYear) onwards.
// It processes both by-year data and all-time aggregated data (year=0).
//
//nolint:dupl // Similar structure to ProcessFrequentCobidders3, but uses different SQL queries.
func (r *Repository) ProcessFrequentCobidders4(
	ctx context.Context,
	threshold float64,
) error {
	start := time.Now()

	// Step 1: Insert base quad data by year.
	logger.Info(ctx, "Step 1: Inserting base quad data by year")
	if _, err := r.pool.Exec(ctx, insertBaseQuadDataByYear); err != nil {
		return fmt.Errorf("step 1 (insert base by year): %w", err)
	}
	logger.Info(ctx, "Step 1 completed", "duration_ms", time.Since(start).Milliseconds())

	// Step 2: Update totals and percentages for by-year data.
	step2Start := time.Now()
	logger.Info(ctx, "Step 2: Updating totals and percentages by year")
	if _, err := r.pool.Exec(ctx, updateQuadTotalsAndPercentagesByYear); err != nil {
		return fmt.Errorf("step 2 (update totals by year): %w", err)
	}
	logger.Info(ctx, "Step 2 completed", "duration_ms", time.Since(step2Start).Milliseconds())

	// Step 3: Update max_percentage for by-year data.
	step3Start := time.Now()
	logger.Info(ctx, "Step 3: Updating max percentage by year")
	if _, err := r.pool.Exec(ctx, updateQuadMaxPercentageByYear); err != nil {
		return fmt.Errorf("step 3 (update max pct by year): %w", err)
	}
	logger.Info(ctx, "Step 3 completed", "duration_ms", time.Since(step3Start).Milliseconds())

	// Step 4: Update hidden flag for by-year data.
	step4Start := time.Now()
	logger.Info(ctx, "Step 4: Updating hidden flag by year")
	if _, err := r.pool.Exec(ctx, updateQuadHiddenByYear, threshold); err != nil {
		return fmt.Errorf("step 4 (update hidden by year): %w", err)
	}
	logger.Info(ctx, "Step 4 completed", "duration_ms", time.Since(step4Start).Milliseconds())

	// Step 5: Insert base quad data for all-time.
	step5Start := time.Now()
	logger.Info(ctx, "Step 5: Inserting base quad data all-time")
	if _, err := r.pool.Exec(ctx, insertBaseQuadDataAllTime); err != nil {
		return fmt.Errorf("step 5 (insert base all-time): %w", err)
	}
	logger.Info(ctx, "Step 5 completed", "duration_ms", time.Since(step5Start).Milliseconds())

	// Step 6: Update totals and percentages for all-time data.
	step6Start := time.Now()
	logger.Info(ctx, "Step 6: Updating totals and percentages all-time")
	if _, err := r.pool.Exec(ctx, updateQuadTotalsAndPercentagesAllTime); err != nil {
		return fmt.Errorf("step 6 (update totals all-time): %w", err)
	}
	logger.Info(ctx, "Step 6 completed", "duration_ms", time.Since(step6Start).Milliseconds())

	// Step 7: Update max_percentage for all-time data.
	step7Start := time.Now()
	logger.Info(ctx, "Step 7: Updating max percentage all-time")
	if _, err := r.pool.Exec(ctx, updateQuadMaxPercentageAllTime); err != nil {
		return fmt.Errorf("step 7 (update max pct all-time): %w", err)
	}
	logger.Info(ctx, "Step 7 completed", "duration_ms", time.Since(step7Start).Milliseconds())

	// Step 8: Update hidden flag for all-time data.
	step8Start := time.Now()
	logger.Info(ctx, "Step 8: Updating hidden flag all-time")
	if _, err := r.pool.Exec(ctx, updateQuadHiddenAllTime, threshold); err != nil {
		return fmt.Errorf("step 8 (update hidden all-time): %w", err)
	}
	logger.Info(ctx, "Step 8 completed", "duration_ms", time.Since(step8Start).Milliseconds())

	logger.Info(ctx, "ProcessFrequentCobidders4 completed",
		"total_duration_ms", time.Since(start).Milliseconds(),
		"threshold", threshold,
	)

	return nil
}
