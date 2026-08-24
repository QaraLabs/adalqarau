package home

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProtectedIndicatorsByYearReadsAnalyticsProjection(t *testing.T) {
	query, err := os.ReadFile("../../../queries/home.sql")
	require.NoError(t, err)
	source := string(query)
	start := strings.Index(source, "-- name: ListProtectedHomeIndicatorsByYear :many")
	end := strings.Index(source[start:], "-- name: ListHomeIndicatorsByRegion")
	require.NotEqual(t, -1, start)
	require.NotEqual(t, -1, end)
	sql := source[start : start+end]

	assert.Contains(t, sql, "FROM analytics_indicators_by_year")
	assert.Contains(t, sql, "indicator = ANY(sqlc.arg(allowed_indicator_ids)::text[])")
	assert.NotContains(t, sql, "UNION ALL")
	assert.NotContains(t, sql, "indicators.shared_supplier_contacts")
}

func TestRegionalIndicatorCountsReadAnalyticsProjection(t *testing.T) {
	query, err := os.ReadFile("../../../queries/home.sql")
	require.NoError(t, err)
	source := string(query)
	start := strings.Index(source, "-- name: ListHomeRegionalIndicatorCounts :many")
	end := strings.Index(source[start:], "-- name: ListHomePartnershipGraphEdges")
	require.NotEqual(t, -1, start)
	require.NotEqual(t, -1, end)
	sql := source[start : start+end]

	assert.Contains(t, sql, "FROM analytics_indicators_by_region")
	assert.Contains(t, sql, "indicator = ANY(sqlc.arg(indicator_ids)::text[])")
	assert.Contains(t, sql, "pending_count > 0")
	assert.NotContains(t, sql, "UNION ALL")
}

func TestHomeIndicatorSummariesDoNotScanSourceTables(t *testing.T) {
	query, err := os.ReadFile("../../../queries/home.sql")
	require.NoError(t, err)
	sql := string(query)

	assert.NotContains(t, sql, "FROM indicators.")
	assert.NotContains(t, sql, "JOIN indicators.")
	assert.NotContains(t, sql, "FROM contracts")
	assert.NotContains(t, sql, "JOIN contracts")
	assert.Contains(t, sql, "FROM analytics_indicators_by_year")
	assert.Contains(t, sql, "FROM analytics_indicators_by_region")
}
