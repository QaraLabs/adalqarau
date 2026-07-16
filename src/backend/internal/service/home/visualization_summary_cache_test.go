package home

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/home/mocks"
)

func TestGetVisualizationIndicatorsSummaryCachesRawRoleIndependentRowsByYear(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	repo := mocks.NewRepositoryMock(t)
	repo.GetVisualizationIndicatorsSummaryMock.Set(
		func(context.Context, int32) ([]homerepo.IndicatorSummary, error) {
			calls.Add(1)
			return []homerepo.IndicatorSummary{
				{
					Indicator: indicatormodel.SeasonalYearEndSpike,
					Counts:    homerepo.IndicatorStatusCounts{Pending: 7},
				},
			}, nil
		},
	)
	service := NewService(repo, nil)

	first, err := service.GetVisualizationIndicatorsSummary(context.Background(), 2025)
	require.NoError(t, err)
	first[0].Pending = 999
	second, err := service.GetVisualizationIndicatorsSummary(context.Background(), 2025)
	require.NoError(t, err)
	_, err = service.GetVisualizationIndicatorsSummary(context.Background(), 2024)
	require.NoError(t, err)

	assert.Equal(t, int32(2), calls.Load())
	require.Len(t, second, 1)
	assert.Equal(t, int64(7), second[0].Pending)
}

func TestInvalidateIndicatorSummariesClearsScopedV2AndRawVisualizationCaches(t *testing.T) {
	t.Parallel()

	service := NewService(nil, nil)
	service.indicatorsSummaryCache["daca:home:indicators_summary:v2:scoped"] = cachedIndicatorsSummary{
		result:    &GetIndicatorsSummaryResult{},
		expiresAt: time.Now().Add(time.Minute),
	}
	service.visualizationSummaryCache[2025] = cachedVisualizationSummary{
		result:    []IndicatorSummary{{Indicator: indicatormodel.SeasonalYearEndSpike}},
		expiresAt: time.Now().Add(time.Minute),
	}

	service.InvalidateIndicatorSummaries()

	assert.Empty(t, service.indicatorsSummaryCache)
	assert.Empty(t, service.visualizationSummaryCache)
}
