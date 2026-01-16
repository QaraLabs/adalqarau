package contract_fragmentation

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

var fragmentationFaktTradeNames = []string{
	"Из одного источника путем прямого заключения договора",
	"Из одного источника путем прямого заключения договора (не ГЗ)",
	"Из одного источника путем прямого заключения договора по питанию обучающихся",
}

func (r *Repository) ProcessContractFragmentations(
	ctx context.Context,
	monthRange int,
	minSum float64,
	maxSum float64,
) error {
	start := time.Now()

	const query = `
		WITH plan_items AS (
			SELECT
				cp.contract_id,
				cp.ref_enstru_code,
				COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count, 0) AS plan_amount
			FROM contract_plans cp
			WHERE cp.ref_enstru_code IS NOT NULL
				AND TRIM(cp.ref_enstru_code) <> ''
				AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count, 0) > 0
		),
		plan_totals AS (
			SELECT
				contract_id,
				SUM(plan_amount) AS total_plan_amount
			FROM plan_items
			GROUP BY contract_id
		),
		payments AS (
			SELECT
				contract_id,
				pay_date,
				pay_sum
			FROM contract_payments
			WHERE pay_date IS NOT NULL
				AND pay_sum > 0
		),
		base AS (
			SELECT
				c.customer_bin,
				c.supplier_bin,
				c.region_id,
				c.fin_year AS year,
				c.fakt_trade_name,
				pi.ref_enstru_code,
				EXTRACT(MONTH FROM p.pay_date)::INTEGER AS month,
				c.id AS contract_id,
				(p.pay_sum * (pi.plan_amount / pt.total_plan_amount)) AS amount
			FROM contracts c
			INNER JOIN payments p ON p.contract_id = c.id
			INNER JOIN plan_items pi ON pi.contract_id = c.id
			INNER JOIN plan_totals pt ON pt.contract_id = c.id
			WHERE c.id = c.root_id
				AND c.parent_id = 0
				AND c.ref_contract_year_type_id = 1
				AND (c.contract_sum BETWEEN $2 AND $3 OR c.fakt_sum BETWEEN $2 AND $3)
				AND c.fakt_trade_name = ANY($4)
				AND pt.total_plan_amount > 0
		),
		monthly AS (
			SELECT
				customer_bin,
				supplier_bin,
				region_id,
				year,
				fakt_trade_name,
				ref_enstru_code,
				month,
				SUM(amount) AS month_sum
			FROM base
			WHERE month BETWEEN 1 AND 12
			GROUP BY customer_bin, supplier_bin, region_id, year, fakt_trade_name, ref_enstru_code, month
		),
		monthly_ranges AS (
			SELECT
				customer_bin,
				supplier_bin,
				region_id,
				year,
				fakt_trade_name,
				ref_enstru_code,
				month,
				month_sum,
				((month - 1) / $1) * $1 + 1 AS month_start,
				LEAST(((month - 1) / $1) * $1 + $1, 12) AS month_end
			FROM monthly
		),
		aggregated AS (
			SELECT
				customer_bin,
				supplier_bin,
				region_id,
				year,
				fakt_trade_name,
				ref_enstru_code,
				month_start,
				month_end,
				SUM(month_sum) AS total_sum,
				AVG(month_sum) AS avg_month_sum,
				COUNT(*) AS months_count,
				jsonb_object_agg(month, month_sum ORDER BY month) AS month_sums
			FROM monthly_ranges
			GROUP BY customer_bin, supplier_bin, region_id, year, fakt_trade_name, ref_enstru_code, month_start, month_end
		),
		contract_counts AS (
			SELECT
				customer_bin,
				supplier_bin,
				region_id,
				year,
				fakt_trade_name,
				ref_enstru_code,
				((month - 1) / $1) * $1 + 1 AS month_start,
				LEAST(((month - 1) / $1) * $1 + $1, 12) AS month_end,
				COUNT(DISTINCT contract_id) AS contract_count
			FROM base
			WHERE month BETWEEN 1 AND 12
			GROUP BY customer_bin, supplier_bin, region_id, year, fakt_trade_name, ref_enstru_code, month_start, month_end
		),
		merged AS (
			SELECT
				ag.customer_bin,
				ag.supplier_bin,
				ag.region_id,
				ag.year,
				ag.fakt_trade_name,
				ag.ref_enstru_code,
				ag.month_start,
				ag.month_end,
				ag.total_sum,
				ag.avg_month_sum,
				ag.months_count,
				cc.contract_count,
				ag.month_sums
			FROM aggregated ag
			INNER JOIN contract_counts cc
				ON ag.customer_bin = cc.customer_bin
				AND ag.supplier_bin = cc.supplier_bin
				AND ag.region_id = cc.region_id
				AND ag.year = cc.year
				AND ag.fakt_trade_name = cc.fakt_trade_name
				AND ag.ref_enstru_code = cc.ref_enstru_code
				AND ag.month_start = cc.month_start
				AND ag.month_end = cc.month_end
		),
		deleted AS (
			DELETE FROM indicators.contract_fragmentation cf
			WHERE NOT EXISTS (
				SELECT 1 FROM merged m
				WHERE m.customer_bin = cf.customer_bin
					AND m.supplier_bin = cf.supplier_bin
					AND m.region_id = cf.region_id
					AND m.year = cf.year
					AND m.fakt_trade_name = cf.fakt_trade_name
					AND m.ref_enstru_code = cf.ref_enstru_code
					AND m.month_start = cf.month_start
					AND m.month_end = cf.month_end
			)
			RETURNING cf.id
		),
		inserted AS (
			INSERT INTO indicators.contract_fragmentation (
				customer_bin, supplier_bin, ref_enstru_code, fakt_trade_name,
				region_id, year, month_start, month_end,
				total_sum, avg_month_sum, months_count, contract_count,
				month_sums, calculated_at
			)
			SELECT
				customer_bin, supplier_bin, ref_enstru_code, fakt_trade_name,
				region_id, year, month_start, month_end,
				total_sum, avg_month_sum, months_count, contract_count,
				month_sums, NOW()
			FROM merged
			ON CONFLICT (customer_bin, supplier_bin, ref_enstru_code, region_id, year, month_start, month_end, fakt_trade_name)
			DO UPDATE SET
				total_sum = EXCLUDED.total_sum,
				avg_month_sum = EXCLUDED.avg_month_sum,
				months_count = EXCLUDED.months_count,
				contract_count = EXCLUDED.contract_count,
				month_sums = EXCLUDED.month_sums,
				calculated_at = EXCLUDED.calculated_at
			WHERE
				indicators.contract_fragmentation.total_sum IS DISTINCT FROM EXCLUDED.total_sum OR
				indicators.contract_fragmentation.avg_month_sum IS DISTINCT FROM EXCLUDED.avg_month_sum OR
				indicators.contract_fragmentation.months_count IS DISTINCT FROM EXCLUDED.months_count OR
				indicators.contract_fragmentation.contract_count IS DISTINCT FROM EXCLUDED.contract_count OR
				indicators.contract_fragmentation.month_sums IS DISTINCT FROM EXCLUDED.month_sums
			RETURNING id
		)
		SELECT
			(SELECT COUNT(*) FROM deleted),
			(SELECT COUNT(*) FROM inserted)
	`

	var deletedCount, upsertedCount int
	err := r.pool.QueryRow(ctx, query, monthRange, minSum, maxSum, fragmentationFaktTradeNames).
		Scan(&deletedCount, &upsertedCount)
	if err != nil {
		return fmt.Errorf("failed to process contract fragmentation: %w", err)
	}

	logger.Info(ctx, "Processed contract fragmentation",
		"deleted", deletedCount,
		"upserted", upsertedCount,
		"month_range", monthRange,
		"min_sum", minSum,
		"max_sum", maxSum,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
