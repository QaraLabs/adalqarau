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
	assert.Contains(t, source, "INTERVAL '90 days'")
	assert.Contains(t, source, "COUNT(DISTINCT NULLIF(supplier_bin, ''))")
}
