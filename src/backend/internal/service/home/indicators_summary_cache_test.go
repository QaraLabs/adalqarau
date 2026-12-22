package home

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

func TestIndicatorsSummaryCacheKeyVersionsAndCanonicalizesAllRegionScopes(t *testing.T) {
	t.Parallel()

	empty := indicatorsSummaryCacheKey(nil, 2025)
	unspecified := indicatorsSummaryCacheKey(region.Regions{region.Unspecified}, 2025)
	astana := indicatorsSummaryCacheKey(region.Regions{region.Astana}, 2025)

	assert.Equal(t, empty, unspecified)
	assert.NotEqual(t, empty, astana)
	assert.True(t, strings.HasPrefix(empty, "daca:home:indicators_summary:v2:"))
}

func TestIndicatorsSummaryMemoryCacheDoesNotShareMutableResults(t *testing.T) {
	t.Parallel()

	lastUpdated := time.Date(2025, time.January, 2, 3, 4, 5, 0, time.UTC)
	wantLastUpdated := lastUpdated
	original := &GetIndicatorsSummaryResult{
		Indicators: []IndicatorSummary{{
			Indicator:   "ANOMALOUS_PRICES",
			Total:       7,
			LastUpdated: &lastUpdated,
		}},
		AvailableYears: []int32{2024, 2025},
	}
	service := NewService(nil, nil, nil)
	service.setCachedIndicatorsSummary("summary", original)

	original.Indicators[0].Total = 99
	*original.Indicators[0].LastUpdated = time.Time{}
	original.AvailableYears[0] = 1900

	first := service.getCachedIndicatorsSummary("summary")
	assert.Equal(t, int64(7), first.Indicators[0].Total)
	assert.Equal(t, wantLastUpdated, *first.Indicators[0].LastUpdated)
	assert.Equal(t, []int32{2024, 2025}, first.AvailableYears)

	first.Indicators[0].Total = 42
	*first.Indicators[0].LastUpdated = time.Time{}
	first.AvailableYears[0] = 2000

	second := service.getCachedIndicatorsSummary("summary")
	assert.Equal(t, int64(7), second.Indicators[0].Total)
	assert.Equal(t, wantLastUpdated, *second.Indicators[0].LastUpdated)
	assert.Equal(t, []int32{2024, 2025}, second.AvailableYears)
	assert.NotSame(t, first, second)
	assert.NotSame(t, first.Indicators[0].LastUpdated, second.Indicators[0].LastUpdated)
}

// failingYears loses its first read of the available years.
type failingYears struct {
	Repository
	yearReads int
}

func (r *failingYears) GetIndicatorsSummary(context.Context, region.Regions, int32) ([]homemodel.IndicatorSummary, error) {
	return []homemodel.IndicatorSummary{{Indicator: "super_dumping", Total: 7}}, nil
}

func (r *failingYears) GetAvailableYears(context.Context) ([]int32, error) {
	r.yearReads++
	if r.yearReads == 1 {
		return nil, errors.New("analytics unavailable")
	}
	return []int32{2024, 2025}, nil
}

func TestIndicatorsSummaryDoesNotCacheAFailedYearsRead(t *testing.T) {
	t.Parallel()

	service := NewService(&failingYears{}, nil, nil)

	first, err := service.GetIndicatorsSummary(t.Context(), nil, 2025)
	require.NoError(t, err)
	assert.Empty(t, first.AvailableYears)
	require.Len(t, first.Indicators, 1)

	second, err := service.GetIndicatorsSummary(t.Context(), nil, 2025)
	require.NoError(t, err)
	assert.Equal(t, []int32{2024, 2025}, second.AvailableYears)
}
