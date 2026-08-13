package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDataQualityRoadmapQueriesKeepSignalQualityGates(t *testing.T) {
	query := readDataQualityRoadmapFile(t, filepath.Join("..", "..", "queries", "data_quality_roadmap.sql"))

	for _, required := range []string{
		"-- name: ProcessPaymentWithoutAct :one",
		"NOT EXISTS (\n            SELECT 1\n            FROM acts",
		"sqlc.arg('act_coverage_threshold')",
		"sqlc.arg('min_cell_contracts')",
		"-- name: ProcessSharedSupplierContacts :one",
		"REGEXP_REPLACE(co.phone, '[^0-9]', '', 'g')",
		"'domain'::text AS contact_type",
		"'address'::text AS contact_type",
		"TRIM(supplier_legal_address) AS legal_address",
		"FROM tender_participants a",
		"INNER JOIN contracts b ON b.customer_bin = a.customer_bin",
		"HAVING COUNT(DISTINCT supplier_bin) BETWEEN 2 AND 10",
		"-- name: ProcessAnomalousPrepayments :one",
		"PERCENTILE_CONT(0.5)",
		"WHEN gs.group_mad_prepayment = 0",
		"sqlc.arg('min_group_size')",
		"sqlc.arg('minimum_robust_deviation')",
	} {
		if !strings.Contains(query, required) {
			t.Errorf("data-quality query is missing %q", required)
		}
	}
	if strings.Contains(query, "indicators.accelerated_payments") {
		t.Fatal("payment-without-act must not depend on accelerated payments")
	}

	if strings.Contains(query, "normalized_contact,\n        contact_type") {
		t.Fatal("normalized contact must not be persisted as a result column")
	}
}

func TestDataQualityRoadmapMigrationDefinesForwardOnlyTables(t *testing.T) {
	migration := readDataQualityRoadmapFile(t, filepath.Join(
		"..", "..", "migrations", "20260809220000_add_data_quality_roadmap_signals.sql",
	))
	semanticFix := readDataQualityRoadmapFile(t, filepath.Join(
		"..", "..", "migrations", "20260811130000_fix_roadmap_indicator_semantics.sql",
	))

	for _, required := range []string{
		"CREATE TABLE IF NOT EXISTS indicators.payment_without_act",
		"CREATE TABLE IF NOT EXISTS indicators.shared_supplier_contacts",
		"CREATE TABLE IF NOT EXISTS indicators.anomalous_prepayment",
		"CHECK (group_size BETWEEN 2 AND 10)",
		"DROP TABLE IF EXISTS indicators.anomalous_prepayment",
	} {
		if !strings.Contains(migration, required) {
			t.Errorf("data-quality migration is missing %q", required)
		}
	}
	if !strings.Contains(semanticFix, "CHECK (contact_type IN ('email', 'phone', 'domain', 'address'))") {
		t.Fatal("semantic fix migration must allow domain and address contacts")
	}
	if !strings.Contains(semanticFix, "ADD COLUMN IF NOT EXISTS ref_units_code") {
		t.Fatal("semantic fix migration must isolate fragmentation unit codes")
	}
}

func readDataQualityRoadmapFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}
