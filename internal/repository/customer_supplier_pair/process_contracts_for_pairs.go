package repository

import "context"

func (r *Repository) ProcessContractsForPairs(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	query := `
		WITH supplier_totals AS (
			SELECT supplier_bin, COUNT(*) AS total_supplier_count
			FROM contracts
			WHERE id = root_id
				AND parent_id = 0
				AND ref_contract_year_type_id = 1
				AND ref_contract_type_id = 1
				AND supplier_bin IS NOT NULL
				AND customer_bin IS NOT NULL
			GROUP BY supplier_bin
		),
		customer_totals AS (
			SELECT customer_bin, COUNT(*) AS total_customer_count
			FROM contracts
			WHERE id = root_id
				AND parent_id = 0
				AND ref_contract_year_type_id = 1
				AND ref_contract_type_id = 1
				AND customer_bin IS NOT NULL
				AND supplier_bin IS NOT NULL
			GROUP BY customer_bin
		),
		deduplicated_data AS (
			SELECT
				c.customer_bin,
				c.supplier_bin,
				COUNT(*) AS count,
				COALESCE(COUNT(*) * 1.0 / NULLIF(st.total_supplier_count, 0), 0) AS supplier_percentage,
				COALESCE(COUNT(*) * 1.0 / NULLIF(ct.total_customer_count, 0), 0) AS customer_percentage,
				false AS is_deleted,
				(COUNT(*) < 5 OR (COALESCE(COUNT(*) * 1.0 / NULLIF(st.total_supplier_count, 0), 0) < 0.7 AND
				COALESCE(COUNT(*) * 1.0 / NULLIF(ct.total_customer_count, 0), 0) < 0.7)) AS hidden,
				c.region_id,
				c.fin_year AS year
			FROM contracts AS c
			LEFT JOIN supplier_totals AS st ON c.supplier_bin = st.supplier_bin
			LEFT JOIN customer_totals AS ct ON c.customer_bin = ct.customer_bin
			WHERE c.customer_bin IS NOT NULL
				AND c.supplier_bin IS NOT NULL
				AND c.ref_contract_year_type_id = 1
				AND c.ref_contract_type_id = 1
				AND c.root_id = c.id
				AND c.parent_id = 0
			GROUP BY c.customer_bin, c.supplier_bin, st.total_supplier_count, ct.total_customer_count, c.region_id, c.fin_year
		)
		INSERT INTO customer_supplier_pairs (
			customer_bin, supplier_bin, count, supplier_percentage, customer_percentage, is_deleted, hidden, region_id, year
		)
		SELECT DISTINCT ON (customer_bin, supplier_bin)
			customer_bin,
			supplier_bin,
			count,
			supplier_percentage,
			customer_percentage,
			is_deleted,
			hidden,
			region_id,
			year
		FROM deduplicated_data
		ON CONFLICT (customer_bin, supplier_bin) DO UPDATE
		SET count = EXCLUDED.count,
			supplier_percentage = EXCLUDED.supplier_percentage,
			customer_percentage = EXCLUDED.customer_percentage,
			is_deleted = EXCLUDED.is_deleted,
			hidden = EXCLUDED.hidden,
			region_id = EXCLUDED.region_id,
			year = EXCLUDED.year
	`

	_, err = tx.ExecContext(ctx, query)
	if err != nil {
		return err
	}

	return nil
}
