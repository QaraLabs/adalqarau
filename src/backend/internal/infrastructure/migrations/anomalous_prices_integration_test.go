package migrations

import (
	"os"
	"testing"
)

func TestAnomalousPricesExcludeInactiveItemsAndNameTriggeringSource(t *testing.T) {
	database, ctx := openMigrationDatabase(t)
	provider := newProvider(t, database, os.DirFS("../../../migrations"))
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin fixture transaction: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO contracts(id, root_id, fin_year, deleted) VALUES (1, 1, 2024, 0), (2, 2, 2025, 0), (3, 3, 2024, 1);
		INSERT INTO contract_plans(id, contract_id, ref_enstru_code, ref_units_code, price, is_active, is_deleted)
		VALUES
			(1, 1, 'gos', 'unit', 100, 1, 0),
			(2, 1, 'gos', 'unit', 100, 1, 0),
			(3, 1, 'gos', 'unit', 200, 1, 0),
			(4, 1, 'gos', 'unit', 500, 0, 0),
			(5, 1, 'gos', 'unit', 500, 1, 1),
			(6, 1, 'ens', 'unit', 100, 1, 0),
			(7, 1, 'ens', 'unit', 100, 1, 0),
			(8, 1, 'ens', 'unit', 100, 1, 0),
			(9, 2, 'other', 'unit', 200, 1, 0),
			(10, 3, 'gos', 'unit', 500, 1, 0),
			(11, 3, 'gos', 'unit', 500, 1, 0),
			(12, 3, 'gos', 'unit', 500, 1, 0);
		INSERT INTO enstru_price_data(id, ref_enstru_code, ref_units_code, year, data, median_price)
		VALUES (1, 'ens', 'unit', 2024, '[1,2,3]', 20), (2, 'other', 'unit', 2025, '[1,2,3]', 20);
	`); err != nil {
		t.Fatalf("seed price samples: %v", err)
	}

	if _, err = tx.ExecContext(ctx, `SELECT * FROM indicators.process_anomalous_prices(NULL, 1, 40)`); err != nil {
		t.Fatalf("process price samples: %v", err)
	}
	var median, deviation int
	var source string
	if err = tx.QueryRowContext(ctx, `
		SELECT goszakup_median_price::int, goszakup_deviation_pct::int, compared_to_source
		FROM indicators.anomalous_prices WHERE contract_plan_id = 3 AND NOT hidden
	`).Scan(&median, &deviation, &source); err != nil {
		t.Fatalf("inspect Goszakup anomaly: %v", err)
	}
	if median != 100 || deviation != 100 || source != "goszakup" {
		t.Fatalf("Goszakup median=%d deviation=%d source=%q, want 100/100/goszakup", median, deviation, source)
	}
	if err = tx.QueryRowContext(ctx, `
		SELECT compared_to_source, goszakup_deviation_pct::int
		FROM indicators.anomalous_prices WHERE contract_plan_id = 6 AND NOT hidden
	`).Scan(&source, &deviation); err != nil {
		t.Fatalf("inspect ENSTRU anomaly: %v", err)
	}
	if source != "enstru" || deviation != 0 {
		t.Fatalf("ENSTRU-only trigger source=%q Goszakup deviation=%d, want enstru/0", source, deviation)
	}
	var staleCount int
	if err = tx.QueryRowContext(ctx, `
		SELECT count(*) FROM indicators.anomalous_prices
		WHERE contract_plan_id IN (4, 5, 10, 11, 12) AND NOT hidden
	`).Scan(&staleCount); err != nil {
		t.Fatalf("inspect stale rows: %v", err)
	}
	if staleCount != 0 {
		t.Fatalf("visible stale plan anomalies=%d, want zero", staleCount)
	}

	if _, err = tx.ExecContext(ctx, `
		UPDATE contract_plans SET is_active = 0 WHERE id = 3;
		SELECT * FROM indicators.process_anomalous_prices(2024, 1, 40);
	`); err != nil {
		t.Fatalf("reprocess after deactivation: %v", err)
	}
	var hidden, otherYearHidden bool
	if err = tx.QueryRowContext(ctx, `
		SELECT
			(SELECT hidden FROM indicators.anomalous_prices WHERE contract_plan_id = 3),
			(SELECT hidden FROM indicators.anomalous_prices WHERE contract_plan_id = 9)
	`).Scan(&hidden, &otherYearHidden); err != nil {
		t.Fatalf("inspect reprocessed rows: %v", err)
	}
	if !hidden || otherYearHidden {
		t.Fatalf("deactivated row hidden=%t other year hidden=%t, want true/false", hidden, otherYearHidden)
	}
}
