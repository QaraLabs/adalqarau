package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

// processContractsQuery aggregates contract data into customer-supplier pairs by year.
const processContractsQuery = `
		WITH base_contracts AS (
			SELECT customer_bin, supplier_bin, region_id, fin_year
			FROM contracts
			WHERE id = root_id
				AND parent_id = 0
				AND ref_contract_year_type_id = 1
				AND ref_contract_type_id = 1
				AND customer_bin IS NOT NULL
				AND supplier_bin IS NOT NULL
				AND fin_year >= 2016
		),
		-- Totals per supplier per year
		supplier_totals AS (
			SELECT supplier_bin, fin_year, COUNT(*) AS total
			FROM base_contracts
			GROUP BY supplier_bin, fin_year
		),
		-- Totals per customer per year
		customer_totals AS (
			SELECT customer_bin, fin_year, COUNT(*) AS total
			FROM base_contracts
			GROUP BY customer_bin, fin_year
		),
		-- Get most frequent region per pair per year
		region_counts AS (
			SELECT customer_bin, supplier_bin, fin_year, region_id, COUNT(*) AS cnt,
				ROW_NUMBER() OVER (
					PARTITION BY customer_bin, supplier_bin, fin_year
					ORDER BY COUNT(*) DESC, region_id ASC
				) AS rn
			FROM base_contracts
			GROUP BY customer_bin, supplier_bin, fin_year, region_id
		),
		pair_data AS (
			SELECT
				c.customer_bin,
				c.supplier_bin,
				c.fin_year AS year,
				COUNT(*) AS count,
				COUNT(*) * 1.0 / NULLIF(st.total, 0) AS supplier_percentage,
				COUNT(*) * 1.0 / NULLIF(ct.total, 0) AS customer_percentage,
				rc.region_id
			FROM base_contracts c
			JOIN supplier_totals st ON c.supplier_bin = st.supplier_bin AND c.fin_year = st.fin_year
			JOIN customer_totals ct ON c.customer_bin = ct.customer_bin AND c.fin_year = ct.fin_year
			JOIN region_counts rc ON rc.customer_bin = c.customer_bin
				AND rc.supplier_bin = c.supplier_bin AND rc.fin_year = c.fin_year AND rc.rn = 1
			GROUP BY c.customer_bin, c.supplier_bin, c.fin_year, st.total, ct.total, rc.region_id
		),
		-- Hide pairs that no longer meet threshold
		hidden_updated AS (
			UPDATE customer_supplier_pairs csp
			SET hidden = true
			WHERE NOT EXISTS (
				SELECT 1 FROM pair_data pd
				WHERE pd.customer_bin = csp.customer_bin
					AND pd.supplier_bin = csp.supplier_bin
					AND pd.year = csp.year
			) AND hidden = false
			RETURNING id
		),
		inserted AS (
			INSERT INTO customer_supplier_pairs (
				customer_bin, supplier_bin, count, supplier_percentage, customer_percentage, hidden, region_id, year, status
			)
			SELECT
				customer_bin,
				supplier_bin,
				count,
				COALESCE(supplier_percentage, 0),
				COALESCE(customer_percentage, 0),
				count < $1 OR (COALESCE(supplier_percentage, 0) < $2 AND COALESCE(customer_percentage, 0) < $2),
				region_id,
				year,
				1
			FROM pair_data
			ON CONFLICT (customer_bin, supplier_bin, year) DO UPDATE SET
				count = EXCLUDED.count,
				supplier_percentage = EXCLUDED.supplier_percentage,
				customer_percentage = EXCLUDED.customer_percentage,
				hidden = EXCLUDED.hidden,
				region_id = EXCLUDED.region_id
			RETURNING customer_bin
		)
		SELECT (SELECT COUNT(*) FROM hidden_updated), (SELECT COUNT(*) FROM inserted)
	`

// ProcessContractsForPairs aggregates contract data into customer-supplier pairs.
func (r *Repository) ProcessContractsForPairs(
	ctx context.Context,
	threshold float64,
	minCount int,
) error {
	start := time.Now()
	var hiddenCount, upsertedCount int
	err := r.pool.QueryRow(ctx, processContractsQuery, minCount, threshold).
		Scan(&hiddenCount, &upsertedCount)
	if err != nil {
		return fmt.Errorf("failed to process customer supplier pairs: %w", err)
	}

	logger.Info(ctx, "Processed customer supplier pairs",
		"hidden", hiddenCount,
		"upserted", upsertedCount,
		"threshold", threshold,
		"min_count", minCount,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
