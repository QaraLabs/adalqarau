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
	assert.Contains(t, source, "DELETE FROM indicators.shared_supplier_contact_dimensions")
	assert.Contains(t, source, "jsonb_agg(")
	assert.Contains(t, source, "ON CONFLICT (signal_id, year, region_id) DO UPDATE SET")
}

func TestListRoadmapSignalsReadsOnlySelectedSafeProjection(t *testing.T) {
	query, err := os.ReadFile("../../../queries/risk_indicators.sql")
	require.NoError(t, err)
	source := string(query)
	start := strings.Index(source, "-- name: ListRoadmapSignals :one")
	end := strings.Index(source[start:], "-- name: ListRiskIndicatorTradeMethods")
	require.NotEqual(t, -1, start)
	require.NotEqual(t, -1, end)
	sql := source[start : start+end]

	for _, indicator := range []string{
		"direct_award_concentration",
		"repeated_need",
		"multi_supplier_fragmentation",
		"payment_without_act",
		"shared_supplier_contacts",
		"anomalous_prepayment",
	} {
		assert.Contains(t, sql, "sqlc.arg(indicator)::text = '"+indicator+"'")
	}
	assert.Contains(t, sql, "m.evidence->'contracts'")
	assert.Contains(t, sql, "m.ref_units_code")
	assert.Contains(t, sql, "c.id = ANY(s.contract_ids)")
	assert.Contains(t, sql, "FROM indicators.shared_supplier_contact_dimensions projection")
	assert.Contains(t, sql, "dimensions.year, dimensions.region_id")
	assert.Contains(t, sql, "projection.year = ANY(sqlc.arg(year_ids)::int[])")
	assert.Contains(t, sql, "projection.region_id = ANY(sqlc.arg(region_ids)::int[])")
	assert.Contains(t, sql, "jsonb_array_elements(projection.method_month_pairs) pair")
	assert.Contains(t, sql, "pair->>0 = ANY(sqlc.arg(trade_method_names)::text[])")
	assert.Contains(t, sql, "(pair->>1)::int = ANY(sqlc.arg(month_ids)::int[])")
	assert.Contains(t, sql, "filtered AS MATERIALIZED")
	assert.Contains(t, sql, "sort_field)::text = 'REGION'")
	for _, filter := range []string{"year_ids", "region_ids", "trade_method_names", "month_ids"} {
		assert.Contains(t, sql, "COALESCE(CARDINALITY(sqlc.arg("+filter+")")
	}
	assert.NotContains(t, sql, "email")
	assert.NotContains(t, sql, "phone")
}

func TestRoadmapSignalProjectionApplicability(t *testing.T) {
	query, err := os.ReadFile("../../../queries/risk_indicators.sql")
	require.NoError(t, err)
	source := string(query)
	start := strings.Index(source, "-- name: ListRoadmapSignals :one")
	end := strings.Index(source[start:], "-- name: ListRiskIndicatorTradeMethods")
	require.NotEqual(t, -1, start)
	require.NotEqual(t, -1, end)
	sql := source[start : start+end]

	tests := []struct {
		indicator string
		want      []string
	}{
		{indicator: "direct_award_concentration", want: []string{"d.ref_enstru_prefix", "d.contract_ids"}},
		{indicator: "repeated_need", want: []string{"r.ref_enstru_code", "r.normalized_description", "r.ref_units_code"}},
		{indicator: "multi_supplier_fragmentation", want: []string{"m.ref_enstru_code", "m.ref_enstru_name", "m.ref_units_code"}},
		{indicator: "payment_without_act", want: []string{"p.ref_enstru_code", "p.ref_enstru_name", "p.ref_units_code"}},
		{indicator: "shared_supplier_contacts", want: []string{"dimensions.year", "dimensions.region_id", "shared_supplier_contact_dimensions", "'{}'::jsonb, '{}'::jsonb"}},
		{indicator: "anomalous_prepayment", want: []string{"a.ref_enstru_code", "cp.desc_ru", "a.ref_units_code"}},
	}
	for _, tt := range tests {
		t.Run(tt.indicator, func(t *testing.T) {
			branchStart := strings.Index(sql, "SELECT '"+tt.indicator+"'")
			require.NotEqual(t, -1, branchStart)
			branchEnd := strings.Index(sql[branchStart:], "UNION ALL")
			if branchEnd == -1 {
				branchEnd = strings.Index(sql[branchStart:], "), filtered")
			}
			require.NotEqual(t, -1, branchEnd)
			branch := sql[branchStart : branchStart+branchEnd]
			for _, expected := range tt.want {
				assert.Contains(t, branch, expected)
			}
		})
	}
}
