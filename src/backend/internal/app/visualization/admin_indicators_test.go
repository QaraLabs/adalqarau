package visualization

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func TestVisualizationAdminMissingAccessServiceReturnsControlledError(t *testing.T) {
	t.Parallel()

	implementation := NewVisualizationServiceServer(slog.New(slog.DiscardHandler), nil, nil)
	ctx := context_info.SetContextInfo(context.Background(), context_info.ContextInfo{
		UserID: 1, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin},
		Regions: region.Regions{region.Unspecified},
	})

	_, err := implementation.resolveVisualizationAccess(ctx)
	require.ErrorIs(t, err, errIndicatorAccessServiceUnavailable)
}

func testVisualizationAccess(regions region.Regions) visualizationAccess {
	return visualizationAccess{ViewerAccess: indicatormodel.ViewerAccess{
		IsAdmin:      true,
		Regions:      regions,
		RegionsKnown: true,
	}}
}

func TestFilterIndicatorYearsIncludesAllPublicIndicators(t *testing.T) {
	values := []homesvc.IndicatorYearData{
		{Indicator: "CONTRACT_SUM_INCREASE"},
		{Indicator: "SEASONAL_YEAR_END_SPIKE"},
		{Indicator: "DUPLICATE_PLAN_COSTS"},
		{Indicator: "UNIT_QUANTITY_ANOMALIES"},
	}
	access := testVisualizationAccess(region.Regions{region.Unspecified})

	filtered := filterIndicatorYears(values, access.canViewNational)

	require.Len(t, filtered, 4)
	assert.Equal(t, "CONTRACT_SUM_INCREASE", filtered[0].Indicator)
	assert.Equal(t, "SEASONAL_YEAR_END_SPIKE", filtered[1].Indicator)
	assert.Equal(t, "DUPLICATE_PLAN_COSTS", filtered[2].Indicator)
	assert.Equal(t, "UNIT_QUANTITY_ANOMALIES", filtered[3].Indicator)
}

func TestScopedAdminCanViewNationalPublicCounts(t *testing.T) {
	values := []homesvc.IndicatorYearData{
		{Indicator: "CONTRACT_SUM_INCREASE"},
		{Indicator: "SEASONAL_YEAR_END_SPIKE"},
	}
	access := testVisualizationAccess(region.Regions{region.Astana})

	filtered := filterIndicatorYears(values, access.canViewNational)

	require.Len(t, filtered, 2)
	assert.Equal(t, "CONTRACT_SUM_INCREASE", filtered[0].Indicator)
	assert.Equal(t, "SEASONAL_YEAR_END_SPIKE", filtered[1].Indicator)
}

func TestFilterRegionIndicatorsIncludesPublicCountsOutsideAssignedRegions(t *testing.T) {
	values := []homesvc.RegionIndicatorData{
		{
			RegionID: int32(region.Astana),
			Indicators: []homesvc.IndicatorCount{
				{Indicator: "CONTRACT_SUM_INCREASE"},
				{Indicator: "SEASONAL_YEAR_END_SPIKE"},
			},
		},
		{
			RegionID: int32(region.Almaty),
			Indicators: []homesvc.IndicatorCount{
				{Indicator: "CONTRACT_SUM_INCREASE"},
				{Indicator: "SEASONAL_YEAR_END_SPIKE"},
			},
		},
	}
	access := testVisualizationAccess(region.Regions{region.Astana})

	filtered := filterRegionIndicators(values, access)

	require.Len(t, filtered[0].Indicators, 2)
	require.Len(t, filtered[1].Indicators, 2)
	assert.Equal(t, "CONTRACT_SUM_INCREASE", filtered[1].Indicators[0].Indicator)
	assert.Equal(t, "SEASONAL_YEAR_END_SPIKE", filtered[1].Indicators[1].Indicator)
}

func TestScopedAdminCanViewPublicRegionalTrendOutsideScope(t *testing.T) {
	access := testVisualizationAccess(region.Regions{region.Astana})

	assert.True(t, access.canViewInRegion("SEASONAL_YEAR_END_SPIKE", int32(region.Astana)))
	assert.True(t, access.canViewInRegion("SEASONAL_YEAR_END_SPIKE", int32(region.Almaty)))
	assert.True(t, access.canViewInRegion("CONTRACT_SUM_INCREASE", int32(region.Almaty)))
}

func TestVisualizationAccessRejectsUnknownIndicators(t *testing.T) {
	access := testVisualizationAccess(region.Regions{region.Unspecified})

	assert.False(t, access.CanView("FUTURE_UNCLASSIFIED_INDICATOR"))
	assert.False(t, access.canViewNational("FUTURE_UNCLASSIFIED_INDICATOR"))
	assert.False(t, access.canViewInRegion("FUTURE_UNCLASSIFIED_INDICATOR", int32(region.Astana)))
}
