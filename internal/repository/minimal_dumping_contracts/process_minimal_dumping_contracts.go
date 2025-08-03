package minimal_dumping_contracts

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func (r *Repository) ProcessMinimalDumpingContracts(ctx context.Context, threshold float64) error {
	const query = `
		WITH plan_sum AS (
			SELECT
				contract_id,
				SUM(amount) AS total_planned
			FROM contract_plans
			WHERE amount > 0
			GROUP BY contract_id
		),
		filtered_contracts AS (
			SELECT
				c.id,
				((COALESCE(p.total_planned, 0) - c.contract_sum) * 100.0) / COALESCE(p.total_planned, 1) AS dumping_percentage,
				COALESCE(p.total_planned, 0) AS total_planned,
				c.contract_sum,
				c.fakt_trade_name,
				c.customer_bin,
				c.supplier_bin,
				c.region_id,
				c.fin_year
			FROM contracts c
			INNER JOIN plan_sum p ON p.contract_id = c.id
			WHERE
				c.id = c.root_id
				AND c.contract_sum > 0
				AND p.total_planned > c.contract_sum
				AND c.contract_sum >= (p.total_planned * (100.0 - $1) / 100.0)
				AND ((p.total_planned - c.contract_sum) * 100.0) / p.total_planned < $1
		),
		deleted AS (
			DELETE FROM minimal_dumping_contracts
			WHERE id NOT IN (SELECT id FROM filtered_contracts)
			RETURNING id
		),
		inserted AS (
			INSERT INTO minimal_dumping_contracts (
				id,
				dumping_percentage,
				total_planned_sum,
				total_contract_sum,
				fakt_trade_name,
				customer_bin,
				supplier_bin,
				region_id,
				year
			)
			SELECT
				id,
				dumping_percentage,
				total_planned,
				contract_sum,
				fakt_trade_name,
				customer_bin,
				supplier_bin,
				region_id,
				fin_year
			FROM filtered_contracts
			ON CONFLICT (id) DO UPDATE SET
				dumping_percentage   = EXCLUDED.dumping_percentage,
				total_planned_sum    = EXCLUDED.total_planned_sum,
				total_contract_sum   = EXCLUDED.total_contract_sum,
				fakt_trade_name      = EXCLUDED.fakt_trade_name,
				customer_bin         = EXCLUDED.customer_bin,
				supplier_bin         = EXCLUDED.supplier_bin,
				region_id            = EXCLUDED.region_id,
				year                 = EXCLUDED.year
			RETURNING id
		)
		SELECT
			(SELECT COUNT(*) FROM deleted) AS deleted_count,
			(SELECT COUNT(*) FROM inserted) AS upserted_count;
	`

	var deletedCount, upsertedCount int
	err := r.pool.QueryRow(ctx, query, threshold).Scan(&deletedCount, &upsertedCount)
	if err != nil {
		return fmt.Errorf("failed to process minimal dumping contracts: %w", err)
	}

	logger.Info(ctx, "Processed minimal_dumping_contracts",
		logger.WithInt("deleted", deletedCount),
		logger.WithInt("upserted", upsertedCount))

	return nil
}
