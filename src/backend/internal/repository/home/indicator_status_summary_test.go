package home

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

var _expectedIndicatorStatusQueryIDs = []string{
	"CONTRACT_SUM_INCREASE",
	"SUPER_DUMPING",
	"MINIMAL_DUMPING",
	"ACCELERATED_PAYMENTS",
	"ANOMALOUS_PRICES",
	"CONTRACT_FRAGMENTATION",
	"PARTNERSHIP_INTENSITY",
	"JOINT_BIDDERS",
	"SEASONAL_YEAR_END_SPIKE",
	"DUPLICATE_PLAN_COSTS",
	"UNIT_QUANTITY_ANOMALIES",
}

type indicatorStatusQueriesStub struct {
	Queries
	params []db.ListIndicatorStatusCountsParams
}

func (s *indicatorStatusQueriesStub) ListIndicatorStatusCounts(
	_ context.Context,
	params db.ListIndicatorStatusCountsParams,
) ([]db.ListIndicatorStatusCountsRow, error) {
	s.params = append(s.params, params)
	rows := make([]db.ListIndicatorStatusCountsRow, 0, len(params.IndicatorIds))
	for index, id := range params.IndicatorIds {
		value := int64(index + 1)
		rows = append(rows, db.ListIndicatorStatusCountsRow{
			Indicator: id, Pending: value, InProgress: value * 2,
			Resolved: value * 3, Rejected: value * 4,
		})
	}
	return rows, nil
}

func (s *indicatorStatusQueriesStub) ListHomeIndicatorAnalyticsUpdatedAt(
	context.Context,
	[]string,
) ([]db.ListHomeIndicatorAnalyticsUpdatedAtRow, error) {
	return nil, nil
}

func TestIndicatorStatusSummariesUseStableCatalogOrderAndRegionParameters(t *testing.T) {
	t.Parallel()

	queries := &indicatorStatusQueriesStub{}
	repository := NewRepository(queries)

	visualization, err := repository.GetVisualizationIndicatorsSummary(context.Background(), 2025)
	require.NoError(t, err)
	home, err := repository.GetIndicatorsSummary(
		context.Background(),
		region.Regions{region.Astana},
		2025,
	)
	require.NoError(t, err)

	require.Len(t, queries.params, 2)
	assert.Equal(t, _expectedIndicatorStatusQueryIDs, queries.params[0].IndicatorIds)
	assert.Empty(t, queries.params[0].RegionIds)
	assert.Equal(t, _expectedIndicatorStatusQueryIDs, queries.params[1].IndicatorIds)
	assert.Equal(t, []int32{int32(region.Astana)}, queries.params[1].RegionIds)
	assert.Equal(t, int32(2025), queries.params[0].Year)
	assert.Equal(t, int32(2025), queries.params[1].Year)

	visualizationIDs := make([]string, 0, len(visualization))
	for index, summary := range visualization {
		visualizationIDs = append(visualizationIDs, summary.Indicator)
		value := int64(index + 1)
		assert.Equal(t, IndicatorStatusCounts{
			Pending: value, InProgress: value * 2,
			Resolved: value * 3, Rejected: value * 4,
		}, summary.Counts)
	}
	assert.Equal(t, _expectedIndicatorStatusQueryIDs, visualizationIDs)

	homeIDs := make([]string, 0, len(home))
	for _, summary := range home {
		homeIDs = append(homeIDs, summary.Indicator)
		assert.NotEmpty(t, summary.Route)
	}
	assert.Equal(t, []string{
		"CONTRACT_SUM_INCREASE",
		"SUPER_DUMPING",
		"MINIMAL_DUMPING",
		"ACCELERATED_PAYMENTS",
		"ANOMALOUS_PRICES",
		"CONTRACT_FRAGMENTATION",
		"SEASONAL_YEAR_END_SPIKE",
		"DUPLICATE_PLAN_COSTS",
		"UNIT_QUANTITY_ANOMALIES",
	}, homeIDs)
}

func TestIndicatorStatusSummaryCanonicalizesAllRegionScopes(t *testing.T) {
	t.Parallel()

	for _, regions := range []region.Regions{nil, {}, {region.Unspecified}} {
		queries := &indicatorStatusQueriesStub{}
		repository := NewRepository(queries)

		_, err := repository.GetIndicatorsSummary(context.Background(), regions, 2025)
		require.NoError(t, err)

		require.Len(t, queries.params, 1)
		assert.Empty(t, queries.params[0].RegionIds)
	}
}
