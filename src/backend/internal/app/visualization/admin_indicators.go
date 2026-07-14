package visualization

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	riskindicatorssvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

var adminOnlyVisualizationIndicators = map[string]string{
	"SEASONAL_YEAR_END_SPIKE": riskindicatorssvc.IndicatorSeasonalYearEndSpike,
	"DUPLICATE_PLAN_COSTS":    riskindicatorssvc.IndicatorDuplicatePlanCosts,
	"UNIT_QUANTITY_ANOMALIES": riskindicatorssvc.IndicatorUnitQuantityAnomalies,
}

type visualizationAccess struct {
	accessibleIndicators map[string]bool
	regions              region.Regions
}

func (impl *Implementation) resolveVisualizationAccess(
	ctx context.Context,
) (visualizationAccess, error) {
	roles, ok := context_info.GetRoles(ctx)
	if !ok || !roles.IsAdmin() {
		return visualizationAccess{accessibleIndicators: map[string]bool{}}, nil
	}

	accessible, err := impl.riskIndicators.AccessibleIndicators(ctx)
	if err != nil {
		return visualizationAccess{}, err
	}
	regions, ok := context_info.GetRegions(ctx)
	if !ok {
		return visualizationAccess{accessibleIndicators: map[string]bool{}}, nil
	}
	return visualizationAccess{accessibleIndicators: accessible, regions: regions}, nil
}

func (access visualizationAccess) canView(indicator string) bool {
	accessFlag, protected := adminOnlyVisualizationIndicators[indicator]
	return !protected || access.accessibleIndicators[accessFlag]
}

func (access visualizationAccess) canViewInRegion(indicator string, regionID int32) bool {
	if !access.canView(indicator) {
		return false
	}
	if _, protected := adminOnlyVisualizationIndicators[indicator]; !protected {
		return true
	}
	allowedRegionIDs, hasAllRegionsAccess := access.regions.AccessFilterInt64s()
	if hasAllRegionsAccess {
		return true
	}
	for _, allowedRegionID := range allowedRegionIDs {
		if int64(regionID) == allowedRegionID {
			return true
		}
	}
	return false
}

func (access visualizationAccess) canViewNational(indicator string) bool {
	if _, protected := adminOnlyVisualizationIndicators[indicator]; !protected {
		return true
	}
	_, hasAllRegionsAccess := access.regions.AccessFilterInt64s()
	return hasAllRegionsAccess && access.canView(indicator)
}

func filterIndicatorYears(
	values []homesvc.IndicatorYearData,
	canView func(string) bool,
) []homesvc.IndicatorYearData {
	result := make([]homesvc.IndicatorYearData, 0, len(values))
	for _, value := range values {
		if canView(value.Indicator) {
			result = append(result, value)
		}
	}
	return result
}

func filterRegionIndicators(
	values []homesvc.RegionIndicatorData,
	access visualizationAccess,
) []homesvc.RegionIndicatorData {
	for index := range values {
		filtered := make([]homesvc.IndicatorCount, 0, len(values[index].Indicators))
		for _, value := range values[index].Indicators {
			if access.canViewInRegion(value.Indicator, values[index].RegionID) {
				filtered = append(filtered, value)
			}
		}
		values[index].Indicators = filtered
	}
	return values
}
