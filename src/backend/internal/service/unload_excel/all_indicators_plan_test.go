package unloadexcel

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/stretchr/testify/assert"
)

func TestPlanAllIndicatorsRequestsPreservesBaseAndClearsIndicatorSorts(t *testing.T) {
	t.Parallel()

	requests := planAllIndicatorsRequests(export.GetIndicatorFilter{
		Page: 3, Limit: 50, SortCriteria: []string{"custom DESC"}, Year: 2024,
	})

	assert.True(t, requests.base.Hidden)
	assert.Equal(t, []string{"custom DESC"}, requests.base.SortCriteria)
	for _, request := range []export.GetIndicatorFilter{
		requests.contractDiff,
		requests.pair,
		requests.problematic,
		requests.dumping,
		requests.minimalDumping,
	} {
		assert.True(t, request.Hidden)
		assert.Empty(t, request.SortCriteria)
		assert.Equal(t, int32(3), request.Page)
		assert.Equal(t, int32(50), request.Limit)
		assert.Equal(t, int32(2024), request.Year)
	}
}
