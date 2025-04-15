package dumping_contracts

import (
	"context"
	"fmt"
)

func (r *Repository) ProcessDumpingContracts(ctx context.Context, threshold float64) error {
	query := `
		INSERT INTO dumping_contracts (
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
			c.id,
			ABS(c.plan_sum - c.contract_sum) / LEAST(c.plan_sum, c.contract_sum) * 100,
			c.plan_sum,
			c.contract_sum,
			c.fakt_trade_name,
			c.customer_bin,
			c.supplier_bin,
			c.region_id,
			c.fin_year
		FROM contracts c
		WHERE
			c.id = c.root_id
			AND c.plan_sum > 0
			AND c.contract_sum > 0
			AND ABS(c.plan_sum - c.contract_sum) / LEAST(c.plan_sum, c.contract_sum) >= $1
		ON CONFLICT (id) DO UPDATE SET
			dumping_percentage = EXCLUDED.dumping_percentage,
			total_planned_sum = EXCLUDED.total_planned_sum,
			total_contract_sum = EXCLUDED.total_contract_sum,
			fakt_trade_name = EXCLUDED.fakt_trade_name,
			customer_bin = EXCLUDED.customer_bin,
			supplier_bin = EXCLUDED.supplier_bin,
			region_id = EXCLUDED.region_id,
			year = EXCLUDED.year;
	`

	_, err := r.pool.Exec(ctx, query, threshold)
	if err != nil {
		return fmt.Errorf("failed to process dumping contracts: %w", err)
	}

	return nil
}
