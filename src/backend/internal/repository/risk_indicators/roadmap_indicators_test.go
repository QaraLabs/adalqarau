package riskindicators

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoadmapIndicatorQueriesKeepMaterializationBoundaries(t *testing.T) {
	query, err := os.ReadFile("../../../queries/roadmap_indicators.sql")
	require.NoError(t, err)
	source := string(query)

	for _, name := range []string{
		"ProcessDirectAwardConcentration",
		"ProcessRepeatedNeeds",
		"ProcessMultiSupplierFragmentation",
	} {
		assert.Equal(t, 1, strings.Count(source, "-- name: "+name+" :one"))
	}
	assert.Contains(t, source, "c.id = c.root_id")
	assert.Contains(t, source, "c.parent_id = 0")
	assert.Contains(t, source, "c.category_direct_amount >= 10000000")
	assert.Contains(t, source, ">= 0.7")
	assert.Contains(t, source, ">= 0.6")
	assert.Contains(t, source, "s.supplier_contract_count >= 3")
	assert.Contains(t, source, "'ref_enstru_prefix', v.ref_enstru_prefix")
	assert.Contains(t, source, "'methods', jsonb_agg(DISTINCT p.fakt_trade_name")
	assert.Contains(t, source, "INTERVAL '90 days'")
	assert.Contains(t, source, "p.fin_year = a.fin_year")
	assert.Contains(t, source, "INTERVAL '29 days'")
	assert.Contains(t, source, "eligible_contracts AS MATERIALIZED")
	assert.Contains(t, source, "FROM eligible_contracts c\n    INNER JOIN contract_plans cp")
	assert.Contains(t, source, "candidate_groups AS MATERIALIZED")
	assert.Contains(t, source, "anchor_windows AS MATERIALIZED (\n    SELECT DISTINCT")
	assert.Contains(t, source, "FROM anchor_windows anchor")
	assert.Contains(t, source, "cp.ref_units_code")
	assert.Contains(t, source, "COUNT(DISTINCT NULLIF(supplier_bin, ''))")
	assert.NotContains(t, source, "sqlc.arg('month_range')")
}

func TestSharedSupplierContactsNormalizesDistinctAddresses(t *testing.T) {
	query, err := os.ReadFile("../../../queries/data_quality_roadmap.sql")
	require.NoError(t, err)
	source := string(query)

	assert.Contains(t, source, "supplier_addresses AS MATERIALIZED")
	assert.Contains(t, source, "SELECT DISTINCT ON (supplier_bin)")
	assert.Contains(t, source, "ORDER BY supplier_bin, COALESCE(last_update_date, crdate) DESC, id DESC")
	assert.Contains(t, source, "AND cg.contact_type <> 'address'\n    UNION ALL")
	assert.Contains(t, source, "AND cg.contact_type = 'address'")
	assert.Contains(t, source, "desired_dimensions AS MATERIALIZED")
	assert.Contains(t, source, "c.id = c.root_id")
	assert.Contains(t, source, "c.parent_id = 0")
	assert.Contains(t, source, "c.fin_year > 0")
	assert.Contains(t, source, "c.region_id > 0")
	assert.Contains(t, source, "DISTINCT supplier_dimensions.contract_id")
	assert.Contains(t, source, "contract_ids = EXCLUDED.contract_ids")
	assert.Contains(t, source, "DELETE FROM indicators.shared_supplier_contact_dimensions")
	assert.Contains(t, source, "jsonb_agg(")
	assert.Contains(t, source, "ON CONFLICT (signal_id, year, region_id) DO UPDATE SET")
}

func TestSharedSupplierContactContractsMigrationDefersBackfill(t *testing.T) {
	migration, err := os.ReadFile(
		"../../../migrations/20260824140000_add_shared_supplier_contact_contracts.sql",
	)
	require.NoError(t, err)
	source := string(migration)

	assert.Contains(t, source, "SET LOCAL lock_timeout = '5s'")
	assert.Contains(t, source, "ADD COLUMN IF NOT EXISTS contract_ids")
	assert.NotContains(t, source, "UPDATE indicators.shared_supplier_contact_dimensions")
	assert.NotContains(t, source, "FROM contracts")
}

func TestIndicatorListIndexesAreConcurrent(t *testing.T) {
	migration, err := os.ReadFile(
		"../../../migrations/20260824200000_add_indicator_list_indexes.sql",
	)
	require.NoError(t, err)
	source := string(migration)

	assert.Contains(t, source, "-- +goose NO TRANSACTION")
	assert.Equal(t, 2, strings.Count(source, "CREATE INDEX CONCURRENTLY"))
	assert.Contains(t, source, "(year, region_id, signal_id)")
	assert.Contains(t, source, "year,\n        region_id,\n        (CASE compared_to_source")
}

func TestHotIndicatorReadIndexesAreConcurrent(t *testing.T) {
	migration, err := os.ReadFile(
		"../../../migrations/20260824220000_optimize_unit_and_shared_indicator_reads.sql",
	)
	require.NoError(t, err)
	source := string(migration)

	assert.Contains(t, source, "-- +goose NO TRANSACTION")
	assert.Equal(t, 4, strings.Count(source, "CREATE INDEX CONCURRENTLY"))
	assert.Contains(t, source, "ABS(zscore) DESC, id")
	assert.Contains(t, source, "shared_supplier_contact_dimensions (year)")
}

func TestListRoadmapSignalsReadsOnlySelectedSafeProjection(t *testing.T) {
	query, err := os.ReadFile("../../../queries/risk_indicators.sql")
	require.NoError(t, err)
	source := string(query)
	queries := []string{
		"ListDirectAwardConcentrationSignals",
		"ListRepeatedNeedSignals",
		"ListMultiSupplierFragmentationSignals",
		"ListPaymentWithoutActSignals",
		"ListSharedSupplierContactSignals",
		"ListAnomalousPrepaymentSignals",
	}
	for _, name := range queries {
		t.Run(name, func(t *testing.T) {
			sql := namedQuery(t, source, name)
			assert.Contains(t, sql, "eligible AS NOT MATERIALIZED")
			if name == "ListSharedSupplierContactSignals" {
				assert.Contains(t, sql, "page_rows AS MATERIALIZED")
			} else {
				assert.Contains(t, sql, "paged AS MATERIALIZED")
			}
			assert.Contains(t, sql, "(SELECT COUNT(*) FROM eligible)")
			assert.NotContains(t, sql, "UNION ALL")
			assert.NotContains(t, sql, "email")
			assert.NotContains(t, sql, "phone")
		})
	}
	assert.Contains(t, namedQuery(t, source, "ListDirectAwardConcentrationSignals"),
		"c.id = ANY(s.contract_ids)")
	shared := namedQuery(t, source, "ListSharedSupplierContactSignals")
	assert.Contains(t, shared, "FROM indicators.shared_supplier_contact_dimensions d")
	assert.Contains(t, shared, "d.contract_ids")
	assert.Contains(t, shared, "jsonb_array_elements(d.method_month_pairs) pair")
	assert.Contains(t, shared, "page_rows AS MATERIALIZED")
	assert.Contains(t, shared, "FROM page_rows p")
	assert.Contains(t, shared, "CASE WHEN CARDINALITY(d.contract_ids) = 0 THEN ARRAY(")
	assert.Contains(t, shared, "c.supplier_bin = ANY(s.supplier_bins)")
	multi := namedQuery(t, source, "ListMultiSupplierFragmentationSignals")
	assert.Contains(t, multi, "ready AS")
	assert.Contains(t, multi, "p.evidence->'contracts'")
	prepayment := namedQuery(t, source, "ListAnomalousPrepaymentSignals")
	assert.Contains(t, prepayment, "FROM paged p LEFT JOIN contract_plans cp")
}

func TestRoadmapSignalProjectionApplicability(t *testing.T) {
	query, err := os.ReadFile("../../../queries/risk_indicators.sql")
	require.NoError(t, err)
	source := string(query)
	tests := []struct {
		query string
		want  []string
	}{
		{query: "ListDirectAwardConcentrationSignals", want: []string{"d.ref_enstru_prefix", "d.contract_ids"}},
		{query: "ListRepeatedNeedSignals", want: []string{"r.ref_enstru_code", "r.normalized_description", "r.ref_units_code"}},
		{query: "ListMultiSupplierFragmentationSignals", want: []string{"m.ref_enstru_code", "m.ref_enstru_name", "m.ref_units_code"}},
		{query: "ListPaymentWithoutActSignals", want: []string{"p.ref_enstru_code", "p.ref_enstru_name", "p.ref_units_code"}},
		{query: "ListSharedSupplierContactSignals", want: []string{"d.year", "d.region_id", "d.contract_ids", "shared_supplier_contact_dimensions"}},
		{query: "ListAnomalousPrepaymentSignals", want: []string{"a.ref_enstru_code", "cp.desc_ru", "a.ref_units_code"}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			sql := namedQuery(t, source, tt.query)
			for _, expected := range tt.want {
				assert.Contains(t, sql, expected)
			}
		})
	}
}

func namedQuery(t *testing.T, source, name string) string {
	t.Helper()
	start := strings.Index(source, "-- name: "+name+" :one")
	require.NotEqual(t, -1, start)
	rest := source[start+1:]
	end := strings.Index(rest, "\n-- name:")
	if end < 0 {
		return source[start:]
	}
	return source[start : start+1+end]
}
