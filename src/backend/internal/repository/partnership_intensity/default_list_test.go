package partnershipintensity

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func TestPartnershipDefaultSortUsesScoreIndex(t *testing.T) {
	field, asc := normalizePartnershipIntensitySort(nil)
	assert.Equal(t, "customer_percentage", field)
	assert.False(t, asc)

	params := buildPartnershipIntensityParams(export.GetIndicatorFilter{Year: 2026})
	assert.True(t, isDefaultPartnershipList(params))

	query, err := os.ReadFile("../../../queries/partnership_intensity.sql")
	require.NoError(t, err)
	sql := namedPartnershipQuery(t, string(query), "ListPartnershipIntensitiesDefault")
	assert.Contains(t, sql, "csp.year = sqlc.arg('year_id')::int")
	assert.Contains(t, sql, "ORDER BY csp.customer_percentage DESC, csp.id")
	assert.NotContains(t, sql, "TRIM(csp.customer_bin)")
	general := namedPartnershipQuery(t, string(query), "ListPartnershipIntensities")
	assert.Equal(t, 1, strings.Count(general, "TRIM(csp.customer_bin)"))
}

func TestPartnershipExplicitMissingBINSortIsPreserved(t *testing.T) {
	field, asc := normalizePartnershipIntensitySort([]string{
		"CASE WHEN customer_bin IS NULL THEN 1 ELSE 0 END ASC",
	})
	assert.Equal(t, "missing_bins", field)
	assert.True(t, asc)
}

func namedPartnershipQuery(t *testing.T, source, name string) string {
	t.Helper()
	start := strings.Index(source, "-- name: "+name)
	require.NotEqual(t, -1, start)
	rest := source[start+1:]
	end := strings.Index(rest, "\n-- name:")
	require.NotEqual(t, -1, end)
	return source[start : start+1+end]
}
