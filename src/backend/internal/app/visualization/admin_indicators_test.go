package visualization

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	riskindicatorssvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
)

func testVisualizationAccess(
	regions region.Regions,
	unitQuantityAccessible bool,
) visualizationAccess {
	return visualizationAccess{
		accessibleIndicators: map[string]bool{
			riskindicatorssvc.IndicatorSeasonalYearEndSpike:  true,
			riskindicatorssvc.IndicatorDuplicatePlanCosts:    true,
			riskindicatorssvc.IndicatorUnitQuantityAnomalies: unitQuantityAccessible,
		},
		regions: regions,
	}
}

func TestFilterIndicatorYearsEnforcesIndicatorAccessFlags(t *testing.T) {
	values := []homesvc.IndicatorYearData{
		{Indicator: "CONTRACT_SUM_INCREASE"},
		{Indicator: "SEASONAL_YEAR_END_SPIKE"},
		{Indicator: "DUPLICATE_PLAN_COSTS"},
		{Indicator: "UNIT_QUANTITY_ANOMALIES"},
	}
	access := testVisualizationAccess(region.Regions{region.Unspecified}, false)

	filtered := filterIndicatorYears(values, access.canViewNational)

	require.Len(t, filtered, 3)
	assert.Equal(t, "CONTRACT_SUM_INCREASE", filtered[0].Indicator)
	assert.Equal(t, "SEASONAL_YEAR_END_SPIKE", filtered[1].Indicator)
	assert.Equal(t, "DUPLICATE_PLAN_COSTS", filtered[2].Indicator)
}

func TestScopedAdminCannotViewNationalProtectedCounts(t *testing.T) {
	values := []homesvc.IndicatorYearData{
		{Indicator: "CONTRACT_SUM_INCREASE"},
		{Indicator: "SEASONAL_YEAR_END_SPIKE"},
	}
	access := testVisualizationAccess(region.Regions{region.Astana}, true)

	filtered := filterIndicatorYears(values, access.canViewNational)

	require.Len(t, filtered, 1)
	assert.Equal(t, "CONTRACT_SUM_INCREASE", filtered[0].Indicator)
}

func TestFilterRegionIndicatorsRestrictsProtectedCountsToAllowedRegions(t *testing.T) {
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
	access := testVisualizationAccess(region.Regions{region.Astana}, true)

	filtered := filterRegionIndicators(values, access)

	require.Len(t, filtered[0].Indicators, 2)
	require.Len(t, filtered[1].Indicators, 1)
	assert.Equal(t, "CONTRACT_SUM_INCREASE", filtered[1].Indicators[0].Indicator)
}

func TestScopedAdminCannotViewProtectedRegionalTrendOutsideScope(t *testing.T) {
	access := testVisualizationAccess(region.Regions{region.Astana}, true)

	assert.True(t, access.canViewInRegion("SEASONAL_YEAR_END_SPIKE", int32(region.Astana)))
	assert.False(t, access.canViewInRegion("SEASONAL_YEAR_END_SPIKE", int32(region.Almaty)))
	assert.True(t, access.canViewInRegion("CONTRACT_SUM_INCREASE", int32(region.Almaty)))
}
