package minimal_dumping

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (r *Repository) ProcessMinimalDumpingContracts(
	ctx context.Context,
	percentageThreshold float64,
	sumThreshold float64,
) error {
	const op = "minimal_dumping.Repository.ProcessMinimalDumpingContracts"

	start := time.Now()

	const query = `
		WITH valid_contracts AS (
			SELECT
				c.id,
				((p.total_planned - c.contract_sum) * 100.0) / p.total_planned AS dumping_percentage,
				p.total_planned,
				c.contract_sum,
				c.crdate::date AS last_contract_date,
				c.fakt_trade_name,
				c.customer_bin,
				c.supplier_bin,
				c.region_id,
				c.fin_year
			FROM contracts c
			INNER JOIN LATERAL (
				SELECT SUM(amount) AS total_planned
				FROM contract_plans cp
				WHERE cp.contract_id = c.id AND cp.amount > 0
			) p ON p.total_planned IS NOT NULL
			WHERE c.id = c.root_id
				AND (c.contract_sum >= $2 OR c.fakt_sum >= $2)
				AND c.contract_sum > 0
				AND p.total_planned > c.contract_sum
				AND c.contract_sum >= (p.total_planned * (100.0 - $1) / 100.0)
				AND ((p.total_planned - c.contract_sum) * 100.0) / p.total_planned < $1
		),
		hidden AS (
			UPDATE indicators.minimal_dumping mdc
			SET hidden = true
			WHERE hidden = false
				AND NOT EXISTS (SELECT 1 FROM valid_contracts vc WHERE vc.id = mdc.id)
			RETURNING mdc.id
		),
		unhidden AS (
			UPDATE indicators.minimal_dumping mdc
			SET hidden = false
			WHERE hidden = true
				AND EXISTS (SELECT 1 FROM valid_contracts vc WHERE vc.id = mdc.id)
			RETURNING mdc.id
		),
		inserted AS (
			INSERT INTO indicators.minimal_dumping (
				id, dumping_percentage, total_planned_sum, total_contract_sum,
				last_contract_date, fakt_trade_name, customer_bin, supplier_bin, region_id, year, hidden
			)
			SELECT
				id, dumping_percentage, total_planned, contract_sum,
				last_contract_date, fakt_trade_name, customer_bin, supplier_bin, region_id, fin_year, false
			FROM valid_contracts
			ON CONFLICT (id) DO UPDATE SET
				dumping_percentage = EXCLUDED.dumping_percentage,
				total_planned_sum = EXCLUDED.total_planned_sum,
				total_contract_sum = EXCLUDED.total_contract_sum,
				last_contract_date = EXCLUDED.last_contract_date,
				fakt_trade_name = EXCLUDED.fakt_trade_name,
				customer_bin = EXCLUDED.customer_bin,
				supplier_bin = EXCLUDED.supplier_bin,
				region_id = EXCLUDED.region_id,
				year = EXCLUDED.year,
				hidden = false
			RETURNING id
		)
		SELECT
			(SELECT COUNT(*) FROM hidden),
			(SELECT COUNT(*) FROM inserted)
	`

	var hiddenCount, upsertedCount int
	err := r.pool.QueryRow(ctx, query, percentageThreshold, sumThreshold).
		Scan(&hiddenCount, &upsertedCount)
	if err != nil {
		return fmt.Errorf("%s: failed to process minimal dumping contracts: %w", op, err)
	}

	logger.Info(ctx, "Processed minimal dumping contracts",
		"op", op,
		"hidden", hiddenCount,
		"upserted", upsertedCount,
		"percentage_threshold", percentageThreshold,
		"sum_threshold", sumThreshold,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
