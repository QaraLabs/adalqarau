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
	rootContractIndex := readDataQualityRoadmapFile(t, filepath.Join(
		"..", "..", "migrations", "20260814120000_add_root_contract_supplier_dimensions_index.sql",
	))
	dimensions := readDataQualityRoadmapFile(t, filepath.Join(
		"..", "..", "migrations", "20260814121000_add_shared_supplier_contact_dimensions.sql",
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
	if !strings.Contains(rootContractIndex, "CREATE INDEX CONCURRENTLY") ||
		!strings.Contains(rootContractIndex, "DROP INDEX CONCURRENTLY IF EXISTS") ||
		!strings.Contains(rootContractIndex, "WHERE id = root_id AND parent_id = 0") {
		t.Fatal("shared-contact backfill requires the partial root-contract supplier index")
	}
	for _, required := range []string{
		"SET LOCAL statement_timeout = '9min'",
		"REFERENCES indicators.shared_supplier_contacts (id) ON DELETE CASCADE",
		"PRIMARY KEY (signal_id, year, region_id)",
		"method_month_pairs JSONB NOT NULL",
		"idx_shared_supplier_contact_dimensions_region_year_signal",
		"jsonb_agg(",
		"c.id = c.root_id",
		"c.parent_id = 0",
		"ON CONFLICT DO NOTHING",
		"year INTEGER NOT NULL CHECK (year > 0)",
		"region_id INTEGER NOT NULL CHECK (region_id > 0)",
		"c.fin_year > 0",
		"c.region_id > 0",
	} {
		if !strings.Contains(dimensions, required) {
			t.Errorf("shared-contact dimension migration is missing %q", required)
		}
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
