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
            CASE
                WHEN plan_sum.total_planned = 0 OR c.contract_sum = 0 THEN 0
                ELSE ABS(plan_sum.total_planned - c.contract_sum) /
                     LEAST(plan_sum.total_planned, c.contract_sum) * 100
            END AS dumping_percentage,
            plan_sum.total_planned,
            c.contract_sum,
            c.fakt_trade_name,
            c.customer_bin,
            c.supplier_bin,
            c.region_id,
            c.fin_year
        FROM contracts c
        INNER JOIN (
            SELECT
                contract_id,
                SUM(amount) AS total_planned
            FROM contract_plans
            WHERE
                amount > 0
            GROUP BY contract_id
        ) plan_sum ON plan_sum.contract_id = c.id
        WHERE
            c.id = c.root_id
            AND c.contract_sum > 0
            AND (
                CASE
                    WHEN plan_sum.total_planned = 0 OR c.contract_sum = 0 THEN 0
                    ELSE ABS(plan_sum.total_planned - c.contract_sum) /
                         LEAST(plan_sum.total_planned, c.contract_sum)
                END >= $1
            )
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
