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

const processFrequentCobiddersQuery = `
	WITH tender_pairs AS (
		SELECT DISTINCT
			LEAST(tp1.supplier_bin, tp2.supplier_bin) AS bin1,
			GREATEST(tp1.supplier_bin, tp2.supplier_bin) AS bin2,
			c.trd_buy_id, c.region_id, c.fin_year
		FROM tender_participants tp1
		JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
			AND tp1.supplier_bin < tp2.supplier_bin
		JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
		WHERE c.fin_year >= 2016
	),
	supplier_totals AS (
		SELECT tp.supplier_bin, c.fin_year, COUNT(DISTINCT c.trd_buy_id) AS total_tenders
		FROM tender_participants tp
		JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= 2016
		GROUP BY tp.supplier_bin, c.fin_year
	),
	pair_stats AS (
		SELECT p.bin1, p.bin2, p.fin_year,
			MODE() WITHIN GROUP (ORDER BY p.region_id) AS region_id,
			COUNT(DISTINCT p.trd_buy_id) AS joint_count,
			st1.total_tenders AS bin1_total, st2.total_tenders AS bin2_total,
			ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
			ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct
		FROM tender_pairs p
		JOIN supplier_totals st1 ON st1.supplier_bin = p.bin1 AND st1.fin_year = p.fin_year
		JOIN supplier_totals st2 ON st2.supplier_bin = p.bin2 AND st2.fin_year = p.fin_year
		GROUP BY p.bin1, p.bin2, p.fin_year, st1.total_tenders, st2.total_tenders
		HAVING COUNT(DISTINCT p.trd_buy_id) >= 3
	),
	filtered_pairs AS (
		SELECT bin1, bin2, joint_count, bin1_total, bin2_total, bin1_pct, bin2_pct,
			GREATEST(bin1_pct, bin2_pct) AS max_pct, region_id, fin_year
		FROM pair_stats WHERE GREATEST(bin1_pct, bin2_pct) >= $1
	),
	hidden_updated AS (
		UPDATE frequent_cobidders fc
		SET hidden = true, updated_at = CURRENT_TIMESTAMP
		WHERE NOT EXISTS (
			SELECT 1 FROM filtered_pairs fp
			WHERE fp.bin1 = fc.participant_bin_1
				AND fp.bin2 = fc.participant_bin_2 AND fp.fin_year = fc.year
		) AND hidden = false
		RETURNING id
	),
	inserted AS (
		INSERT INTO frequent_cobidders (
			participant_bin_1, participant_bin_2, joint_tender_count,
			participant_1_total, participant_2_total, participant_1_percentage,
			participant_2_percentage, max_percentage, region_id, year, status, hidden
		)
		SELECT bin1, bin2, joint_count, bin1_total, bin2_total,
			bin1_pct, bin2_pct, max_pct, region_id, fin_year, 1, false
		FROM filtered_pairs
		ON CONFLICT (participant_bin_1, participant_bin_2, year) DO UPDATE SET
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
func (r *Repository) ProcessFrequentCobidders(
	ctx context.Context,
	threshold float64,
) error {
	start := time.Now()

	var hiddenCount, upsertedCount int
	err := r.pool.QueryRow(ctx, processFrequentCobiddersQuery, threshold).
		Scan(&hiddenCount, &upsertedCount)
	if err != nil {
		return fmt.Errorf("failed to process frequent cobidders: %w", err)
	}

	logger.Info(ctx, "Processed frequent cobidders",
		"hidden", hiddenCount,
		"upserted", upsertedCount,
		"threshold", threshold,
		"start_year", dataStartYear,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
