package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	contractStatusID   = 390
	contractYearTypeID = 1
	contractTypeID     = 1
)

const (
	subjectTypeCustomer = 2
	subjectTypeSupplier = 3
)

func (r *Repository) ProcessProblematicContracts(
	ctx context.Context,
	paymentDays int,
	sumThreshold float64,
) error {
	const op = "repository.Repository.ProcessProblematicContracts"

	start := time.Now()

	const query = `
		WITH valid_contracts AS (
			SELECT
				c.id,
				c.contract_number_sys,
				c.crdate,
				cp.pay_date,
				cp.pay_sum,
				COALESCE(array_agg(a.type_act::text) FILTER (WHERE a.type_act IS NOT NULL), ARRAY[]::text[]) AS act_types,
				c.customer_bin,
				c.supplier_bin,
				c.region_id,
				c.fin_year,
				c.fakt_trade_name
			FROM contracts c
			INNER JOIN LATERAL (
				SELECT cp.pay_date, cp.pay_sum
				FROM contract_payments cp
				WHERE cp.contract_id = c.id
					AND cp.pay_date - c.crdate < $6 * INTERVAL '1 day'
				ORDER BY cp.pay_date ASC
				LIMIT 1
			) cp ON TRUE
			LEFT JOIN acts a ON a.contract_id = c.id
			WHERE c.ref_contract_status_id = $1
				AND c.ref_contract_year_type_id = $2
				AND c.ref_contract_type_id = $3
				AND c.organizer = false
				AND c.ref_subject_type_id IN ($4, $5)
				AND (c.contract_sum >= $7 OR c.fakt_sum >= $7)
			GROUP BY c.id, c.contract_number_sys, c.crdate, cp.pay_date, cp.pay_sum
		),
		deleted AS (
			DELETE FROM indicators.accelerated_payments pc
			WHERE NOT EXISTS (
				SELECT 1 FROM valid_contracts vc
				WHERE vc.contract_number_sys = pc.contract_number_sys
			)
			RETURNING pc.id
		),
		inserted AS (
			INSERT INTO indicators.accelerated_payments (
				id, contract_number_sys, crdate, pay_date, act_types, pay_sum,
				customer_bin, supplier_bin, year, region_id, fakt_trade_name
			)
			SELECT
				id, contract_number_sys, crdate, pay_date, act_types, pay_sum,
				customer_bin, supplier_bin, fin_year, region_id, fakt_trade_name
			FROM valid_contracts
			ON CONFLICT (contract_number_sys) DO UPDATE SET
				id = EXCLUDED.id,
				crdate = EXCLUDED.crdate,
				pay_date = EXCLUDED.pay_date,
				act_types = EXCLUDED.act_types,
				pay_sum = EXCLUDED.pay_sum,
				customer_bin = EXCLUDED.customer_bin,
				supplier_bin = EXCLUDED.supplier_bin,
				year = EXCLUDED.year,
				region_id = EXCLUDED.region_id,
				fakt_trade_name = EXCLUDED.fakt_trade_name
			RETURNING id
		)
		SELECT
			(SELECT COUNT(*) FROM deleted),
			(SELECT COUNT(*) FROM inserted)
	`

	var deletedCount, upsertedCount int
	err := r.pool.QueryRow(ctx, query,
		contractStatusID,
		contractYearTypeID,
		contractTypeID,
		subjectTypeCustomer,
		subjectTypeSupplier,
		paymentDays,
		sumThreshold,
	).Scan(&deletedCount, &upsertedCount)
	if err != nil {
		return fmt.Errorf("%s: failed to process problematic contracts: %w", op, err)
	}

	logger.Info(ctx, "Processed problematic contracts",
		"op", op,
		"deleted", deletedCount,
		"upserted", upsertedCount,
		"payment_days", paymentDays,
		"sum_threshold", sumThreshold,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
