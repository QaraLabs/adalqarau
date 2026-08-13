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
	assert.Contains(t, sql, "r.evidence->'suppliers'")
	assert.Contains(t, sql, "m.evidence->'contracts'")
	assert.Contains(t, sql, "m.ref_units_code")
	assert.Contains(t, sql, "c.id = r.anchor_contract_id")
	assert.Contains(t, sql, "c.id = ANY(s.contract_ids)")
	assert.Contains(t, sql, "c.supplier_bin = ANY(s.supplier_bins)")
	assert.Contains(t, sql, "s.indicator <> 'shared_supplier_contacts'")
	for _, filter := range []string{"year_ids", "region_ids", "trade_method_names", "month_ids"} {
		assert.Contains(t, sql, "COALESCE(CARDINALITY(sqlc.arg("+filter+")")
	}
	assert.NotContains(t, sql, "email")
	assert.NotContains(t, sql, "phone")
}
