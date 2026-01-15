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
		UPDATE frequent_cobidders fc
		SET hidden = true, updated_at = CURRENT_TIMESTAMP
		WHERE NOT EXISTS (
			SELECT 1 FROM filtered_pairs fp
			WHERE fp.bin1 = fc.participant_bin_1
				AND fp.bin2 = fc.participant_bin_2 AND fp.fin_year = fc.year AND fp.month = fc.month
		) AND hidden = false
		RETURNING id
	),
	inserted AS (
		INSERT INTO frequent_cobidders (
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
		UPDATE frequent_cobidders fc
		SET hidden = true, updated_at = CURRENT_TIMESTAMP
		WHERE fc.year = 0 AND fc.month = 0 AND NOT EXISTS (
			SELECT 1 FROM filtered_pairs fp
			WHERE fp.bin1 = fc.participant_bin_1
				AND fp.bin2 = fc.participant_bin_2
		) AND hidden = false
		RETURNING id
	),
	inserted AS (
		INSERT INTO frequent_cobidders (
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

// ProcessFrequentCobidders identifies pairs of suppliers that frequently bid together.
// Data is processed from 2016 (dataStartYear) onwards.
// It processes both by-year data and all-time aggregated data (year=0).
func (r *Repository) ProcessFrequentCobidders(
	ctx context.Context,
	threshold float64,
) error {
	start := time.Now()

	// Process by year
	var hiddenCountByYear, upsertedCountByYear int
	err := r.pool.QueryRow(ctx, processFrequentCobiddersQueryByYear, threshold).
		Scan(&hiddenCountByYear, &upsertedCountByYear)
	if err != nil {
		return fmt.Errorf("failed to process frequent cobidders by year: %w", err)
	}

	logger.Info(ctx, "Processed frequent cobidders by year",
		"hidden", hiddenCountByYear,
		"upserted", upsertedCountByYear,
		"threshold", threshold,
		"start_year", dataStartYear,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	// Process all time (year=0)
	startAllTime := time.Now()
	var hiddenCountAllTime, upsertedCountAllTime int
	err = r.pool.QueryRow(ctx, processFrequentCobiddersQueryAllTime, threshold).
		Scan(&hiddenCountAllTime, &upsertedCountAllTime)
	if err != nil {
		return fmt.Errorf("failed to process frequent cobidders all time: %w", err)
	}

	logger.Info(ctx, "Processed frequent cobidders all time",
		"hidden", hiddenCountAllTime,
		"upserted", upsertedCountAllTime,
		"threshold", threshold,
		"duration_ms", time.Since(startAllTime).Milliseconds(),
	)

	return nil
}

// processFrequentCobidders3QueryByYear processes frequent cobidders triples by year.
const processFrequentCobidders3QueryByYear = `
	WITH tender_triples AS (
		SELECT DISTINCT
			tp1.supplier_bin AS bin1,
			tp2.supplier_bin AS bin2,
			tp3.supplier_bin AS bin3,
			c.trd_buy_id, c.region_id, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month
		FROM tender_participants tp1
		JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
			AND tp1.supplier_bin < tp2.supplier_bin
		JOIN tender_participants tp3 ON tp1.trd_buy_id = tp3.trd_buy_id
			AND tp2.supplier_bin < tp3.supplier_bin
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
	triple_stats AS (
		SELECT t.bin1, t.bin2, t.bin3, t.fin_year, t.month,
			MODE() WITHIN GROUP (ORDER BY t.region_id) AS region_id,
			COUNT(DISTINCT t.trd_buy_id) AS joint_count,
			st1.total_tenders AS bin1_total, st2.total_tenders AS bin2_total, st3.total_tenders AS bin3_total,
			ROUND((COUNT(DISTINCT t.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
			ROUND((COUNT(DISTINCT t.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct,
			ROUND((COUNT(DISTINCT t.trd_buy_id)::numeric / st3.total_tenders * 100), 1) AS bin3_pct
		FROM tender_triples t
		JOIN supplier_totals st1 ON st1.supplier_bin = t.bin1 AND st1.fin_year = t.fin_year AND st1.month = t.month
		JOIN supplier_totals st2 ON st2.supplier_bin = t.bin2 AND st2.fin_year = t.fin_year AND st2.month = t.month
		JOIN supplier_totals st3 ON st3.supplier_bin = t.bin3 AND st3.fin_year = t.fin_year AND st3.month = t.month
		GROUP BY t.bin1, t.bin2, t.bin3, t.fin_year, t.month, st1.total_tenders, st2.total_tenders, st3.total_tenders
		HAVING COUNT(DISTINCT t.trd_buy_id) >= 3
	),
	filtered_triples AS (
		SELECT bin1, bin2, bin3, joint_count, bin1_total, bin2_total, bin3_total,
			bin1_pct, bin2_pct, bin3_pct,
			GREATEST(bin1_pct, bin2_pct, bin3_pct) AS max_pct, region_id, fin_year, month
		FROM triple_stats WHERE GREATEST(bin1_pct, bin2_pct, bin3_pct) >= $1
	),
	hidden_updated AS (
		UPDATE frequent_cobidders_3 fc
		SET hidden = true, updated_at = CURRENT_TIMESTAMP
		WHERE NOT EXISTS (
			SELECT 1 FROM filtered_triples fp
			WHERE fp.bin1 = fc.participant_bin_1
				AND fp.bin2 = fc.participant_bin_2
				AND fp.bin3 = fc.participant_bin_3
				AND fp.fin_year = fc.year AND fp.month = fc.month
		) AND hidden = false
		RETURNING id
	),
	inserted AS (
		INSERT INTO frequent_cobidders_3 (
			participant_bin_1, participant_bin_2, participant_bin_3, joint_tender_count,
			participant_1_total, participant_2_total, participant_3_total,
			participant_1_percentage, participant_2_percentage, participant_3_percentage,
			max_percentage, region_id, year, month, status, hidden
		)
		SELECT bin1, bin2, bin3, joint_count, bin1_total, bin2_total, bin3_total,
			bin1_pct, bin2_pct, bin3_pct, max_pct, region_id, fin_year, month, 1, false
		FROM filtered_triples
		ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, year, month) DO UPDATE SET
			joint_tender_count = EXCLUDED.joint_tender_count,
			participant_1_total = EXCLUDED.participant_1_total,
			participant_2_total = EXCLUDED.participant_2_total,
			participant_3_total = EXCLUDED.participant_3_total,
			participant_1_percentage = EXCLUDED.participant_1_percentage,
			participant_2_percentage = EXCLUDED.participant_2_percentage,
			participant_3_percentage = EXCLUDED.participant_3_percentage,
			max_percentage = EXCLUDED.max_percentage,
			region_id = EXCLUDED.region_id,
			hidden = false,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	)
	SELECT (SELECT COUNT(*) FROM hidden_updated), (SELECT COUNT(*) FROM inserted)
`

// processFrequentCobidders3QueryAllTime processes frequent cobidders triples for all time (year=0).
const processFrequentCobidders3QueryAllTime = `
	WITH tender_triples AS (
		SELECT DISTINCT
			tp1.supplier_bin AS bin1,
			tp2.supplier_bin AS bin2,
			tp3.supplier_bin AS bin3,
			c.trd_buy_id, c.region_id
		FROM tender_participants tp1
		JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
			AND tp1.supplier_bin < tp2.supplier_bin
		JOIN tender_participants tp3 ON tp1.trd_buy_id = tp3.trd_buy_id
			AND tp2.supplier_bin < tp3.supplier_bin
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
	triple_stats AS (
		SELECT t.bin1, t.bin2, t.bin3,
			MODE() WITHIN GROUP (ORDER BY t.region_id) AS region_id,
			COUNT(DISTINCT t.trd_buy_id) AS joint_count,
			st1.total_tenders AS bin1_total, st2.total_tenders AS bin2_total, st3.total_tenders AS bin3_total,
			ROUND((COUNT(DISTINCT t.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
			ROUND((COUNT(DISTINCT t.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct,
			ROUND((COUNT(DISTINCT t.trd_buy_id)::numeric / st3.total_tenders * 100), 1) AS bin3_pct
		FROM tender_triples t
		JOIN supplier_totals st1 ON st1.supplier_bin = t.bin1
		JOIN supplier_totals st2 ON st2.supplier_bin = t.bin2
		JOIN supplier_totals st3 ON st3.supplier_bin = t.bin3
		GROUP BY t.bin1, t.bin2, t.bin3, st1.total_tenders, st2.total_tenders, st3.total_tenders
		HAVING COUNT(DISTINCT t.trd_buy_id) >= 3
	),
	filtered_triples AS (
		SELECT bin1, bin2, bin3, joint_count, bin1_total, bin2_total, bin3_total,
			bin1_pct, bin2_pct, bin3_pct,
			GREATEST(bin1_pct, bin2_pct, bin3_pct) AS max_pct, region_id,
			0 AS fin_year, 0 AS month
		FROM triple_stats WHERE GREATEST(bin1_pct, bin2_pct, bin3_pct) >= $1
	),
	hidden_updated AS (
		UPDATE frequent_cobidders_3 fc
		SET hidden = true, updated_at = CURRENT_TIMESTAMP
		WHERE fc.year = 0 AND fc.month = 0 AND NOT EXISTS (
			SELECT 1 FROM filtered_triples fp
			WHERE fp.bin1 = fc.participant_bin_1
				AND fp.bin2 = fc.participant_bin_2
				AND fp.bin3 = fc.participant_bin_3
		) AND hidden = false
		RETURNING id
	),
	inserted AS (
		INSERT INTO frequent_cobidders_3 (
			participant_bin_1, participant_bin_2, participant_bin_3, joint_tender_count,
			participant_1_total, participant_2_total, participant_3_total,
			participant_1_percentage, participant_2_percentage, participant_3_percentage,
			max_percentage, region_id, year, month, status, hidden
		)
		SELECT bin1, bin2, bin3, joint_count, bin1_total, bin2_total, bin3_total,
			bin1_pct, bin2_pct, bin3_pct, max_pct, region_id, fin_year, month, 1, false
		FROM filtered_triples
		ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, year, month) DO UPDATE SET
			joint_tender_count = EXCLUDED.joint_tender_count,
			participant_1_total = EXCLUDED.participant_1_total,
			participant_2_total = EXCLUDED.participant_2_total,
			participant_3_total = EXCLUDED.participant_3_total,
			participant_1_percentage = EXCLUDED.participant_1_percentage,
			participant_2_percentage = EXCLUDED.participant_2_percentage,
			participant_3_percentage = EXCLUDED.participant_3_percentage,
			max_percentage = EXCLUDED.max_percentage,
			region_id = EXCLUDED.region_id,
			hidden = false,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	)
	SELECT (SELECT COUNT(*) FROM hidden_updated), (SELECT COUNT(*) FROM inserted)
`

// ProcessFrequentCobidders3 identifies triples of suppliers that frequently bid together.
// Data is processed from 2016 (dataStartYear) onwards.
// It processes both by-year data and all-time aggregated data (year=0).
func (r *Repository) ProcessFrequentCobidders3(
	ctx context.Context,
	threshold float64,
) error {
	start := time.Now()

	// Process by year
	var hiddenCountByYear, upsertedCountByYear int
	err := r.pool.QueryRow(ctx, processFrequentCobidders3QueryByYear, threshold).
		Scan(&hiddenCountByYear, &upsertedCountByYear)
	if err != nil {
		return fmt.Errorf("failed to process frequent cobidders triples by year: %w", err)
	}

	logger.Info(ctx, "Processed frequent cobidders triples by year",
		"hidden", hiddenCountByYear,
		"upserted", upsertedCountByYear,
		"threshold", threshold,
		"start_year", dataStartYear,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	// Process all time (year=0)
	startAllTime := time.Now()
	var hiddenCountAllTime, upsertedCountAllTime int
	err = r.pool.QueryRow(ctx, processFrequentCobidders3QueryAllTime, threshold).
		Scan(&hiddenCountAllTime, &upsertedCountAllTime)
	if err != nil {
		return fmt.Errorf("failed to process frequent cobidders triples all time: %w", err)
	}

	logger.Info(ctx, "Processed frequent cobidders triples all time",
		"hidden", hiddenCountAllTime,
		"upserted", upsertedCountAllTime,
		"threshold", threshold,
		"duration_ms", time.Since(startAllTime).Milliseconds(),
	)

	return nil
}

// processFrequentCobidders4QueryByYear processes frequent cobidders quadruples by year.
const processFrequentCobidders4QueryByYear = `
	WITH tender_quads AS (
		SELECT DISTINCT
			tp1.supplier_bin AS bin1,
			tp2.supplier_bin AS bin2,
			tp3.supplier_bin AS bin3,
			tp4.supplier_bin AS bin4,
			c.trd_buy_id, c.region_id, c.fin_year,
			COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month
		FROM tender_participants tp1
		JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
			AND tp1.supplier_bin < tp2.supplier_bin
		JOIN tender_participants tp3 ON tp1.trd_buy_id = tp3.trd_buy_id
			AND tp2.supplier_bin < tp3.supplier_bin
		JOIN tender_participants tp4 ON tp1.trd_buy_id = tp4.trd_buy_id
			AND tp3.supplier_bin < tp4.supplier_bin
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
	quad_stats AS (
		SELECT q.bin1, q.bin2, q.bin3, q.bin4, q.fin_year, q.month,
			MODE() WITHIN GROUP (ORDER BY q.region_id) AS region_id,
			COUNT(DISTINCT q.trd_buy_id) AS joint_count,
			st1.total_tenders AS bin1_total, st2.total_tenders AS bin2_total,
			st3.total_tenders AS bin3_total, st4.total_tenders AS bin4_total,
			ROUND((COUNT(DISTINCT q.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
			ROUND((COUNT(DISTINCT q.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct,
			ROUND((COUNT(DISTINCT q.trd_buy_id)::numeric / st3.total_tenders * 100), 1) AS bin3_pct,
			ROUND((COUNT(DISTINCT q.trd_buy_id)::numeric / st4.total_tenders * 100), 1) AS bin4_pct
		FROM tender_quads q
		JOIN supplier_totals st1 ON st1.supplier_bin = q.bin1 AND st1.fin_year = q.fin_year AND st1.month = q.month
		JOIN supplier_totals st2 ON st2.supplier_bin = q.bin2 AND st2.fin_year = q.fin_year AND st2.month = q.month
		JOIN supplier_totals st3 ON st3.supplier_bin = q.bin3 AND st3.fin_year = q.fin_year AND st3.month = q.month
		JOIN supplier_totals st4 ON st4.supplier_bin = q.bin4 AND st4.fin_year = q.fin_year AND st4.month = q.month
		GROUP BY q.bin1, q.bin2, q.bin3, q.bin4, q.fin_year, q.month,
			st1.total_tenders, st2.total_tenders, st3.total_tenders, st4.total_tenders
		HAVING COUNT(DISTINCT q.trd_buy_id) >= 3
	),
	filtered_quads AS (
		SELECT bin1, bin2, bin3, bin4, joint_count, bin1_total, bin2_total, bin3_total, bin4_total,
			bin1_pct, bin2_pct, bin3_pct, bin4_pct,
			GREATEST(bin1_pct, bin2_pct, bin3_pct, bin4_pct) AS max_pct, region_id, fin_year, month
		FROM quad_stats WHERE GREATEST(bin1_pct, bin2_pct, bin3_pct, bin4_pct) >= $1
	),
	hidden_updated AS (
		UPDATE frequent_cobidders_4 fc
		SET hidden = true, updated_at = CURRENT_TIMESTAMP
		WHERE NOT EXISTS (
			SELECT 1 FROM filtered_quads fp
			WHERE fp.bin1 = fc.participant_bin_1
				AND fp.bin2 = fc.participant_bin_2
				AND fp.bin3 = fc.participant_bin_3
				AND fp.bin4 = fc.participant_bin_4
				AND fp.fin_year = fc.year AND fp.month = fc.month
		) AND hidden = false
		RETURNING id
	),
	inserted AS (
		INSERT INTO frequent_cobidders_4 (
			participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, joint_tender_count,
			participant_1_total, participant_2_total, participant_3_total, participant_4_total,
			participant_1_percentage, participant_2_percentage, participant_3_percentage, participant_4_percentage,
			max_percentage, region_id, year, month, status, hidden
		)
		SELECT bin1, bin2, bin3, bin4, joint_count, bin1_total, bin2_total, bin3_total, bin4_total,
			bin1_pct, bin2_pct, bin3_pct, bin4_pct, max_pct, region_id, fin_year, month, 1, false
		FROM filtered_quads
		ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year, month) DO UPDATE SET
			joint_tender_count = EXCLUDED.joint_tender_count,
			participant_1_total = EXCLUDED.participant_1_total,
			participant_2_total = EXCLUDED.participant_2_total,
			participant_3_total = EXCLUDED.participant_3_total,
			participant_4_total = EXCLUDED.participant_4_total,
			participant_1_percentage = EXCLUDED.participant_1_percentage,
			participant_2_percentage = EXCLUDED.participant_2_percentage,
			participant_3_percentage = EXCLUDED.participant_3_percentage,
			participant_4_percentage = EXCLUDED.participant_4_percentage,
			max_percentage = EXCLUDED.max_percentage,
			region_id = EXCLUDED.region_id,
			hidden = false,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	)
	SELECT (SELECT COUNT(*) FROM hidden_updated), (SELECT COUNT(*) FROM inserted)
`

// processFrequentCobidders4QueryAllTime processes frequent cobidders quadruples for all time (year=0).
const processFrequentCobidders4QueryAllTime = `
	WITH tender_quads AS (
		SELECT DISTINCT
			tp1.supplier_bin AS bin1,
			tp2.supplier_bin AS bin2,
			tp3.supplier_bin AS bin3,
			tp4.supplier_bin AS bin4,
			c.trd_buy_id, c.region_id
		FROM tender_participants tp1
		JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
			AND tp1.supplier_bin < tp2.supplier_bin
		JOIN tender_participants tp3 ON tp1.trd_buy_id = tp3.trd_buy_id
			AND tp2.supplier_bin < tp3.supplier_bin
		JOIN tender_participants tp4 ON tp1.trd_buy_id = tp4.trd_buy_id
			AND tp3.supplier_bin < tp4.supplier_bin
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
	quad_stats AS (
		SELECT q.bin1, q.bin2, q.bin3, q.bin4,
			MODE() WITHIN GROUP (ORDER BY q.region_id) AS region_id,
			COUNT(DISTINCT q.trd_buy_id) AS joint_count,
			st1.total_tenders AS bin1_total, st2.total_tenders AS bin2_total,
			st3.total_tenders AS bin3_total, st4.total_tenders AS bin4_total,
			ROUND((COUNT(DISTINCT q.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
			ROUND((COUNT(DISTINCT q.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct,
			ROUND((COUNT(DISTINCT q.trd_buy_id)::numeric / st3.total_tenders * 100), 1) AS bin3_pct,
			ROUND((COUNT(DISTINCT q.trd_buy_id)::numeric / st4.total_tenders * 100), 1) AS bin4_pct
		FROM tender_quads q
		JOIN supplier_totals st1 ON st1.supplier_bin = q.bin1
		JOIN supplier_totals st2 ON st2.supplier_bin = q.bin2
		JOIN supplier_totals st3 ON st3.supplier_bin = q.bin3
		JOIN supplier_totals st4 ON st4.supplier_bin = q.bin4
		GROUP BY q.bin1, q.bin2, q.bin3, q.bin4,
			st1.total_tenders, st2.total_tenders, st3.total_tenders, st4.total_tenders
		HAVING COUNT(DISTINCT q.trd_buy_id) >= 3
	),
	filtered_quads AS (
		SELECT bin1, bin2, bin3, bin4, joint_count, bin1_total, bin2_total, bin3_total, bin4_total,
			bin1_pct, bin2_pct, bin3_pct, bin4_pct,
			GREATEST(bin1_pct, bin2_pct, bin3_pct, bin4_pct) AS max_pct, region_id,
			0 AS fin_year, 0 AS month
		FROM quad_stats WHERE GREATEST(bin1_pct, bin2_pct, bin3_pct, bin4_pct) >= $1
	),
	hidden_updated AS (
		UPDATE frequent_cobidders_4 fc
		SET hidden = true, updated_at = CURRENT_TIMESTAMP
		WHERE fc.year = 0 AND fc.month = 0 AND NOT EXISTS (
			SELECT 1 FROM filtered_quads fp
			WHERE fp.bin1 = fc.participant_bin_1
				AND fp.bin2 = fc.participant_bin_2
				AND fp.bin3 = fc.participant_bin_3
				AND fp.bin4 = fc.participant_bin_4
		) AND hidden = false
		RETURNING id
	),
	inserted AS (
		INSERT INTO frequent_cobidders_4 (
			participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, joint_tender_count,
			participant_1_total, participant_2_total, participant_3_total, participant_4_total,
			participant_1_percentage, participant_2_percentage, participant_3_percentage, participant_4_percentage,
			max_percentage, region_id, year, month, status, hidden
		)
		SELECT bin1, bin2, bin3, bin4, joint_count, bin1_total, bin2_total, bin3_total, bin4_total,
			bin1_pct, bin2_pct, bin3_pct, bin4_pct, max_pct, region_id, fin_year, month, 1, false
		FROM filtered_quads
		ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year, month) DO UPDATE SET
			joint_tender_count = EXCLUDED.joint_tender_count,
			participant_1_total = EXCLUDED.participant_1_total,
			participant_2_total = EXCLUDED.participant_2_total,
			participant_3_total = EXCLUDED.participant_3_total,
			participant_4_total = EXCLUDED.participant_4_total,
			participant_1_percentage = EXCLUDED.participant_1_percentage,
			participant_2_percentage = EXCLUDED.participant_2_percentage,
			participant_3_percentage = EXCLUDED.participant_3_percentage,
			participant_4_percentage = EXCLUDED.participant_4_percentage,
			max_percentage = EXCLUDED.max_percentage,
			region_id = EXCLUDED.region_id,
			hidden = false,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	)
	SELECT (SELECT COUNT(*) FROM hidden_updated), (SELECT COUNT(*) FROM inserted)
`

// ProcessFrequentCobidders4 identifies quadruples of suppliers that frequently bid together.
// Data is processed from 2016 (dataStartYear) onwards.
// It processes both by-year data and all-time aggregated data (year=0).
func (r *Repository) ProcessFrequentCobidders4(
	ctx context.Context,
	threshold float64,
) error {
	start := time.Now()

	// Process by year
	var hiddenCountByYear, upsertedCountByYear int
	err := r.pool.QueryRow(ctx, processFrequentCobidders4QueryByYear, threshold).
		Scan(&hiddenCountByYear, &upsertedCountByYear)
	if err != nil {
		return fmt.Errorf("failed to process frequent cobidders quadruples by year: %w", err)
	}

	logger.Info(ctx, "Processed frequent cobidders quadruples by year",
		"hidden", hiddenCountByYear,
		"upserted", upsertedCountByYear,
		"threshold", threshold,
		"start_year", dataStartYear,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	// Process all time (year=0)
	startAllTime := time.Now()
	var hiddenCountAllTime, upsertedCountAllTime int
	err = r.pool.QueryRow(ctx, processFrequentCobidders4QueryAllTime, threshold).
		Scan(&hiddenCountAllTime, &upsertedCountAllTime)
	if err != nil {
		return fmt.Errorf("failed to process frequent cobidders quadruples all time: %w", err)
	}

	logger.Info(ctx, "Processed frequent cobidders quadruples all time",
		"hidden", hiddenCountAllTime,
		"upserted", upsertedCountAllTime,
		"threshold", threshold,
		"duration_ms", time.Since(startAllTime).Milliseconds(),
	)

	return nil
}
