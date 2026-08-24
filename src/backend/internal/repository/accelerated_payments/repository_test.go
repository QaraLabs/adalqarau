package acceleratedpayments

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func TestDefaultProblematicContractsListUsesPagedIDs(t *testing.T) {
	params := buildParams(export.GetIndicatorFilter{Year: 2026, Limit: 20})
	require.True(t, isDefaultList(params))

	query, err := os.ReadFile("../../../queries/accelerated_payments.sql")
	require.NoError(t, err)
	source := string(query)
	start := strings.Index(source, "-- name: GetProblematicContractsDefault :many")
	end := strings.Index(source[start:], "-- name: GetProblematicContractsAll :many")
	require.NotEqual(t, -1, start)
	require.NotEqual(t, -1, end)
	sql := source[start : start+end]

	assert.Contains(t, sql, "paged_ids AS MATERIALIZED")
	assert.Less(t, strings.Index(sql, "LIMIT sqlc.arg('limit_count')"),
		strings.Index(sql, "LEFT JOIN contracts"))
	assert.Contains(t, sql, "INNER JOIN indicators.accelerated_payments pc ON pc.id = page.id")
}

func TestAdvancedProblematicContractsListKeepsGeneralQuery(t *testing.T) {
	params := buildParams(export.GetIndicatorFilter{
		Year: 2026, SortCriteria: []string{"pc.pay_sum DESC"},
	})
	assert.False(t, isDefaultList(params))
}
