package visualization

import (
	"context"
	"errors"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

var errIndicatorAccessServiceUnavailable = errors.New("indicator access service is unavailable")

type visualizationAccess struct {
	indicatormodel.ViewerAccess
}

func (impl *Implementation) resolveVisualizationAccess(
	ctx context.Context,
) (visualizationAccess, error) {
	roles, ok := context_info.GetRoles(ctx)
	if !ok || !roles.IsAdmin() {
		return visualizationAccess{}, nil
	}
	if impl.riskIndicators == nil {
		return visualizationAccess{}, errIndicatorAccessServiceUnavailable
	}

	accessible, err := impl.riskIndicators.AccessibleIndicators(ctx)
	if err != nil {
		return visualizationAccess{}, err
	}
	regions, ok := context_info.GetRegions(ctx)
	return visualizationAccess{ViewerAccess: indicatormodel.ViewerAccess{
		IsAdmin:            true,
		AccessibleFeatures: accessible,
		Regions:            regions,
		RegionsKnown:       ok,
	}}, nil
}

func (access visualizationAccess) canView(indicator string) bool {
	return access.CanView(indicator)
}

func (access visualizationAccess) canViewInRegion(indicator string, regionID int32) bool {
	return access.CanViewRegion(indicator, regionID)
}

func (access visualizationAccess) canViewNational(indicator string) bool {
	return access.CanViewNational(indicator)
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
