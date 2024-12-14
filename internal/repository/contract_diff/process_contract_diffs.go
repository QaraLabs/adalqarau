package contract_diff

import "context"

func (r *Repository) ProcessContractDiffs(ctx context.Context, threshold float64) error {
	queryDiffs := `
		WITH root_contracts AS (
			SELECT id AS firstID, contract_sum, contract_sum_wnds, fakt_sum, fakt_sum_wnds, customer_bin, supplier_bin
			FROM contracts
			WHERE parent_id = 0 AND ref_contract_year_type_id = 1
		),
		leaf_contracts AS (
			SELECT lc.id AS lastID, lc.root_id, lc.contract_sum, lc.contract_sum_wnds, lc.fakt_sum, lc.fakt_sum_wnds
			FROM contracts lc
			WHERE lc.parent_id IS NOT NULL AND ref_contract_year_type_id = 1
			  AND NOT EXISTS (SELECT 1 FROM contracts ic WHERE ic.parent_id = lc.id)
		)
		INSERT INTO contract_diffs (
			last_id, first_id, contract_sum_diff_percent,
			contract_sum_wnds_diff_percent, fakt_sum_diff_percent,
			fakt_sum_wnds_diff_percent, calculated_at, customer_bin, supplier_bin
		)
		SELECT
			leaf.lastID,
			root.firstID,
			CASE WHEN root.contract_sum != 0 THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100 ELSE NULL END AS contract_sum_diff_percent,
			CASE WHEN root.contract_sum_wnds != 0 THEN ((leaf.contract_sum_wnds - root.contract_sum_wnds) / root.contract_sum_wnds) * 100 ELSE NULL END AS contract_sum_wnds_diff_percent,
			CASE WHEN root.fakt_sum != 0 THEN ((leaf.fakt_sum - root.fakt_sum) / root.fakt_sum) * 100 ELSE NULL END AS fakt_sum_diff_percent,
			CASE WHEN root.fakt_sum_wnds != 0 THEN ((leaf.fakt_sum_wnds - root.fakt_sum_wnds) / root.fakt_sum_wnds) * 100 ELSE NULL END AS fakt_sum_wnds_diff_percent,
			NOW(),
			root.customer_bin,
			root.supplier_bin
		FROM leaf_contracts leaf
		JOIN root_contracts root ON leaf.root_id = root.firstID
		WHERE
			CASE WHEN root.contract_sum != 0 THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100 ELSE 0 END > $1 OR
			CASE WHEN root.contract_sum_wnds != 0 THEN ((leaf.contract_sum_wnds - root.contract_sum_wnds) / root.contract_sum_wnds) * 100 ELSE 0 END > $1 OR
			CASE WHEN root.fakt_sum != 0 THEN ((leaf.fakt_sum - root.fakt_sum) / root.fakt_sum) * 100 ELSE 0 END > $1 OR
			CASE WHEN root.fakt_sum_wnds != 0 THEN ((leaf.fakt_sum_wnds - root.fakt_sum_wnds) / root.fakt_sum_wnds) * 100 ELSE 0 END > $1
		ON CONFLICT (last_id, first_id) DO UPDATE SET
			contract_sum_diff_percent = EXCLUDED.contract_sum_diff_percent,
			contract_sum_wnds_diff_percent = EXCLUDED.contract_sum_wnds_diff_percent,
			fakt_sum_diff_percent = EXCLUDED.fakt_sum_diff_percent,
			fakt_sum_wnds_diff_percent = EXCLUDED.fakt_sum_wnds_diff_percent,
			calculated_at = EXCLUDED.calculated_at
		WHERE
			(contract_diffs.contract_sum_diff_percent IS DISTINCT FROM EXCLUDED.contract_sum_diff_percent OR
			 contract_diffs.contract_sum_wnds_diff_percent IS DISTINCT FROM EXCLUDED.contract_sum_wnds_diff_percent OR
			 contract_diffs.fakt_sum_diff_percent IS DISTINCT FROM EXCLUDED.fakt_sum_diff_percent OR
			 contract_diffs.fakt_sum_wnds_diff_percent IS DISTINCT FROM EXCLUDED.fakt_sum_wnds_diff_percent)
			AND
			(EXCLUDED.contract_sum_diff_percent > $1 OR
			 EXCLUDED.contract_sum_wnds_diff_percent > $1 OR
			 EXCLUDED.fakt_sum_diff_percent > $1 OR
			 EXCLUDED.fakt_sum_wnds_diff_percent > $1);
	`

	_, err := r.db.ExecContext(ctx, queryDiffs, threshold)
	if err != nil {
		return err
	}

	queryCount := `
		UPDATE contract_diffs
		SET contract_count = sub.count
		FROM (
			SELECT
				root_id AS first_id,
				COUNT(*) AS count
			FROM contracts
			GROUP BY root_id
		) sub
		WHERE contract_diffs.first_id = sub.first_id;
	`

	_, err = r.db.ExecContext(ctx, queryCount)
	return err
}
