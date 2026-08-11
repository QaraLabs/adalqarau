package home

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

var _expectedIndicatorSignalQueryIDs = []string{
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
	"DIRECT_AWARD_CONCENTRATION",
	"REPEATED_NEED",
	"MULTI_SUPPLIER_FRAGMENTATION",
	"PAYMENT_WITHOUT_ACT",
	"SHARED_SUPPLIER_CONTACTS",
	"ANOMALOUS_PREPAYMENT",
}

type indicatorSignalQueriesStub struct {
	Queries
	params []db.ListIndicatorSignalCountsParams
}

func (s *indicatorSignalQueriesStub) ListIndicatorSignalCounts(
	_ context.Context,
	params db.ListIndicatorSignalCountsParams,
) ([]db.ListIndicatorSignalCountsRow, error) {
	s.params = append(s.params, params)
	rows := make([]db.ListIndicatorSignalCountsRow, 0, len(params.IndicatorIds))
	for index, id := range params.IndicatorIds {
		rows = append(rows, db.ListIndicatorSignalCountsRow{
			Indicator: id,
			Total:     int64(index + 1),
		})
	}
	return rows, nil
}

func (s *indicatorSignalQueriesStub) ListHomeIndicatorAnalyticsUpdatedAt(
	context.Context,
	[]string,
) ([]db.ListHomeIndicatorAnalyticsUpdatedAtRow, error) {
	return nil, nil
}

func TestIndicatorSignalSummariesUseStableCatalogOrderAndRegionParameters(t *testing.T) {
	t.Parallel()

	queries := &indicatorSignalQueriesStub{}
	repository := NewRepository(queries)

	visualization, err := repository.GetVisualizationIndicatorsSummary(t.Context(), 2025)
	require.NoError(t, err)
	home, err := repository.GetIndicatorsSummary(
		t.Context(),
		region.Regions{region.Astana},
		2025,
	)
	require.NoError(t, err)

	require.Len(t, queries.params, 2)
	assert.Equal(t, _expectedIndicatorSignalQueryIDs, queries.params[0].IndicatorIds)
	assert.Empty(t, queries.params[0].RegionIds)
	assert.Equal(t, _expectedIndicatorSignalQueryIDs, queries.params[1].IndicatorIds)
	assert.Equal(t, []int32{int32(region.Astana)}, queries.params[1].RegionIds)

	for index, summary := range visualization {
		assert.Equal(t, int64(index+1), summary.Total)
	}
	assert.Len(t, home, 15)
}
