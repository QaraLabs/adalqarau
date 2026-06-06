package contract_sum_increase

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (r *Repository) ProcessContractDiffs(
	ctx context.Context,
	percentageThreshold float64,
	sumThreshold float64,
) error {
	const op = "contract_sum_increase.Repository.ProcessContractDiffs"

	start := time.Now()

	const query = `
		WITH valid_diffs AS (
			SELECT
				leaf.id AS last_id,
				root.id AS first_id,
				CASE WHEN root.contract_sum != 0
					THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100
				END AS contract_sum_diff_percent,
				CASE WHEN root.fakt_sum != 0
					THEN ((leaf.fakt_sum - root.fakt_sum) / root.fakt_sum) * 100
				END AS fakt_sum_diff_percent,
				root.customer_bin,
				root.supplier_bin,
				root.region_id,
				root.fin_year AS year,
				root.fakt_trade_name,
				(SELECT COUNT(*) FROM contracts c WHERE c.root_id = root.id) AS contract_count,
				root.contract_sum AS first_contract_sum,
				leaf.contract_sum AS last_contract_sum,
				leaf.crdate::date AS last_contract_date
			FROM contracts root
			JOIN contracts leaf ON leaf.root_id = root.id
				AND leaf.parent_id IS NOT NULL
				AND leaf.ref_contract_year_type_id = 1
				AND NOT EXISTS (SELECT 1 FROM contracts ic WHERE ic.parent_id = leaf.id)
			WHERE root.parent_id = 0
				AND root.ref_contract_year_type_id = 1
				AND (root.contract_sum >= $2 OR root.fakt_sum >= $2)
				AND CASE WHEN root.contract_sum != 0
					THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100
					ELSE 0
				END > $1
		),
		root_contracts AS (
			SELECT DISTINCT first_id AS root_id
			FROM valid_diffs
		),
		contract_chain AS (
			INSERT INTO indicators.contract_sum_increase_contracts (
				root_id,
				contract_id,
				contract_sum,
				fakt_sum,
				parent_id,
				customer_bin,
				supplier_bin,
				crdate,
				last_update_date,
				fin_year
			)
			SELECT
				c.root_id,
				c.id,
				c.contract_sum,
				c.fakt_sum,
				c.parent_id,
				c.customer_bin,
				c.supplier_bin,
				c.crdate,
				c.last_update_date,
				c.fin_year
			FROM contracts c
			JOIN root_contracts rc ON rc.root_id = c.root_id
			ON CONFLICT (root_id, contract_id) DO UPDATE SET
				contract_sum = EXCLUDED.contract_sum,
				fakt_sum = EXCLUDED.fakt_sum,
				parent_id = EXCLUDED.parent_id,
				customer_bin = EXCLUDED.customer_bin,
				supplier_bin = EXCLUDED.supplier_bin,
				crdate = EXCLUDED.crdate,
				last_update_date = EXCLUDED.last_update_date,
				fin_year = EXCLUDED.fin_year
			RETURNING contract_id
		),
		hidden AS (
			UPDATE indicators.contract_sum_increase cd
			SET hidden = true
			WHERE hidden = false
				AND NOT EXISTS (
					SELECT 1 FROM valid_diffs vd
					WHERE vd.last_id = cd.last_id AND vd.first_id = cd.first_id
				)
			RETURNING cd.last_id
		),
		unhidden AS (
			UPDATE indicators.contract_sum_increase cd
			SET hidden = false
			WHERE hidden = true
				AND EXISTS (
					SELECT 1 FROM valid_diffs vd
					WHERE vd.last_id = cd.last_id AND vd.first_id = cd.first_id
				)
			RETURNING cd.last_id
		),
		inserted AS (
			INSERT INTO indicators.contract_sum_increase (
				last_id, first_id, contract_sum_diff_percent, fakt_sum_diff_percent,
				calculated_at, customer_bin, supplier_bin, region_id, year, fakt_trade_name, contract_count,
				first_contract_sum, last_contract_sum, last_contract_date, hidden
			)
			SELECT
				last_id, first_id, contract_sum_diff_percent, fakt_sum_diff_percent,
				NOW(), customer_bin, supplier_bin, region_id, year, fakt_trade_name, contract_count,
				first_contract_sum, last_contract_sum, last_contract_date, false
			FROM valid_diffs
			ON CONFLICT (last_id, first_id) DO UPDATE SET
				contract_sum_diff_percent = EXCLUDED.contract_sum_diff_percent,
				fakt_sum_diff_percent = EXCLUDED.fakt_sum_diff_percent,
				calculated_at = EXCLUDED.calculated_at,
				region_id = EXCLUDED.region_id,
				year = EXCLUDED.year,
				fakt_trade_name = EXCLUDED.fakt_trade_name,
				contract_count = EXCLUDED.contract_count,
				first_contract_sum = EXCLUDED.first_contract_sum,
				last_contract_sum = EXCLUDED.last_contract_sum,
				last_contract_date = EXCLUDED.last_contract_date,
				hidden = false
			WHERE
				indicators.contract_sum_increase.contract_sum_diff_percent IS DISTINCT FROM EXCLUDED.contract_sum_diff_percent OR
				indicators.contract_sum_increase.fakt_sum_diff_percent IS DISTINCT FROM EXCLUDED.fakt_sum_diff_percent OR
				indicators.contract_sum_increase.region_id IS DISTINCT FROM EXCLUDED.region_id OR
				indicators.contract_sum_increase.year IS DISTINCT FROM EXCLUDED.year OR
				indicators.contract_sum_increase.fakt_trade_name IS DISTINCT FROM EXCLUDED.fakt_trade_name OR
				indicators.contract_sum_increase.contract_count IS DISTINCT FROM EXCLUDED.contract_count OR
				indicators.contract_sum_increase.first_contract_sum IS DISTINCT FROM EXCLUDED.first_contract_sum OR
				indicators.contract_sum_increase.last_contract_sum IS DISTINCT FROM EXCLUDED.last_contract_sum OR
				indicators.contract_sum_increase.last_contract_date IS DISTINCT FROM EXCLUDED.last_contract_date OR
				indicators.contract_sum_increase.hidden IS DISTINCT FROM false
			RETURNING last_id
		)
		SELECT
			(SELECT COUNT(*) FROM hidden),
			(SELECT COUNT(*) FROM inserted)
	`

	var hiddenCount, upsertedCount int
	err := r.pool.QueryRow(ctx, query, percentageThreshold, sumThreshold).
		Scan(&hiddenCount, &upsertedCount)
	if err != nil {
		return fmt.Errorf("%s: failed to process contract diffs: %w", op, err)
	}

	logger.Info(ctx, "Processed contract diffs",
		"op", op,
		"hidden", hiddenCount,
		"upserted", upsertedCount,
		"percentage_threshold", percentageThreshold,
		"sum_threshold", sumThreshold,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
