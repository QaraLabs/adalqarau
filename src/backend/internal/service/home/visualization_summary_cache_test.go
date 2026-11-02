package home

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
)

// countingSummaries answers the one read the cache sits in front of. Repository
// stays nil so that any other call fails the test.
type countingSummaries struct {
	Repository
	calls atomic.Int32
}

func (r *countingSummaries) GetVisualizationIndicatorsSummary(context.Context, int32) ([]homemodel.IndicatorSummary, error) {
	r.calls.Add(1)
	return []homemodel.IndicatorSummary{
		{
			Indicator: indicator.SeasonalYearEndSpike,
			Total:     7,
		},
	}, nil
}

func TestGetVisualizationIndicatorsSummaryCachesRawRoleIndependentRowsByYear(t *testing.T) {
	t.Parallel()

	repo := &countingSummaries{}
	service := NewService(repo, nil, nil)

	first, err := service.GetVisualizationIndicatorsSummary(context.Background(), 2025)
	require.NoError(t, err)
	first[0].Total = 999
	second, err := service.GetVisualizationIndicatorsSummary(context.Background(), 2025)
	require.NoError(t, err)
	_, err = service.GetVisualizationIndicatorsSummary(context.Background(), 2024)
	require.NoError(t, err)

	assert.Equal(t, int32(2), repo.calls.Load())
	require.Len(t, second, 1)
	assert.Equal(t, int64(7), second[0].Total)
}

func TestInvalidateIndicatorSummariesClearsScopedV2AndRawVisualizationCaches(t *testing.T) {
	t.Parallel()

	service := NewService(nil, nil, nil)
	service.indicatorsSummaryCache["daca:home:indicators_summary:v2:scoped"] = cachedIndicatorsSummary{
		result:    &GetIndicatorsSummaryResult{},
		expiresAt: time.Now().Add(time.Minute),
	}
	service.visualizationSummaryCache[2025] = cachedVisualizationSummary{
		result:    []IndicatorSummary{{Indicator: indicator.SeasonalYearEndSpike}},
		expiresAt: time.Now().Add(time.Minute),
	}

	service.InvalidateIndicatorSummaries()

	assert.Empty(t, service.indicatorsSummaryCache)
	assert.Empty(t, service.visualizationSummaryCache)
}
