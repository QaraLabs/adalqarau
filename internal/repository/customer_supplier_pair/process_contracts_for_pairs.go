package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func (r *Repository) ProcessContractsForPairs(
	ctx context.Context,
	threshold float64,
	minCount int,
) error {
	start := time.Now()

	const query = `
		WITH base_contracts AS (
			SELECT customer_bin, supplier_bin, region_id, fin_year
			FROM contracts
			WHERE id = root_id
				AND parent_id = 0
				AND ref_contract_year_type_id = 1
				AND ref_contract_type_id = 1
				AND customer_bin IS NOT NULL
				AND supplier_bin IS NOT NULL
		),
		supplier_totals AS (
			SELECT supplier_bin, COUNT(*) AS total
			FROM base_contracts
			GROUP BY supplier_bin
		),
		customer_totals AS (
			SELECT customer_bin, COUNT(*) AS total
			FROM base_contracts
			GROUP BY customer_bin
		),
		pair_data AS (
			SELECT
				c.customer_bin,
				c.supplier_bin,
				COUNT(*) AS count,
				COUNT(*) * 1.0 / NULLIF(st.total, 0) AS supplier_percentage,
				COUNT(*) * 1.0 / NULLIF(ct.total, 0) AS customer_percentage,
				MODE() WITHIN GROUP (ORDER BY c.region_id) AS region_id,
				MAX(c.fin_year) AS year
			FROM base_contracts c
			JOIN supplier_totals st ON c.supplier_bin = st.supplier_bin
			JOIN customer_totals ct ON c.customer_bin = ct.customer_bin
			GROUP BY c.customer_bin, c.supplier_bin, st.total, ct.total
		),
		inserted AS (
			INSERT INTO customer_supplier_pairs (
				customer_bin, supplier_bin, count, supplier_percentage, customer_percentage, hidden, region_id, year
			)
			SELECT
				customer_bin,
				supplier_bin,
				count,
				COALESCE(supplier_percentage, 0),
				COALESCE(customer_percentage, 0),
				count < $1 OR (COALESCE(supplier_percentage, 0) < $2 AND COALESCE(customer_percentage, 0) < $2),
				region_id,
				year
			FROM pair_data
			ON CONFLICT (customer_bin, supplier_bin) DO UPDATE SET
				count = EXCLUDED.count,
				supplier_percentage = EXCLUDED.supplier_percentage,
				customer_percentage = EXCLUDED.customer_percentage,
				hidden = EXCLUDED.hidden,
				region_id = EXCLUDED.region_id,
				year = EXCLUDED.year
			RETURNING customer_bin
		)
		SELECT COUNT(*) FROM inserted
	`

	var upsertedCount int
	err := r.pool.QueryRow(ctx, query, minCount, threshold).Scan(&upsertedCount)
	if err != nil {
		return fmt.Errorf("failed to process customer supplier pairs: %w", err)
	}

	logger.Info(ctx, "Processed customer supplier pairs",
		"upserted", upsertedCount,
		"threshold", threshold,
		"min_count", minCount,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
