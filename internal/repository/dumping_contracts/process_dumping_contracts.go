package dumping_contracts

import (
	"context"
	"fmt"
)

func (r *Repository) ProcessDumpingContracts(ctx context.Context, threshold float64) error {
	deleteQuery := `
        DELETE FROM dumping_contracts dc
        USING contracts c
        INNER JOIN (
            SELECT
                contract_id,
                SUM(amount) AS total_planned
            FROM contract_plans
            WHERE amount > 0
            GROUP BY contract_id
        ) plan_sum ON plan_sum.contract_id = c.id
        WHERE
            dc.id = c.id
            AND (
                c.id != c.root_id OR
                c.contract_sum <= 0 OR
                plan_sum.total_planned <= c.contract_sum OR
                (plan_sum.total_planned - c.contract_sum) / plan_sum.total_planned * 100 < $1
            );
    `

	insertQuery := `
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
            (plan_sum.total_planned - c.contract_sum) / plan_sum.total_planned * 100 AS dumping_percentage,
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
            WHERE amount > 0
            GROUP BY contract_id
        ) plan_sum ON plan_sum.contract_id = c.id
        WHERE
            c.id = c.root_id
            AND c.contract_sum > 0
            AND plan_sum.total_planned > c.contract_sum
            AND (plan_sum.total_planned - c.contract_sum) / plan_sum.total_planned * 100 >= $1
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

	if _, err := r.pool.Exec(ctx, deleteQuery, threshold); err != nil {
		return fmt.Errorf("failed to clean dumping contracts: %w", err)
	}

	if _, err := r.pool.Exec(ctx, insertQuery, threshold); err != nil {
		return fmt.Errorf("failed to process dumping contracts: %w", err)
	}

	return nil
}
