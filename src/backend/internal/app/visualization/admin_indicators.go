package visualization

import (
	"context"
	"errors"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	regionmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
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
	regions = normalizeVisualizationRegions(regions)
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

func (access visualizationAccess) nationalProtectedIndicatorIDs() []string {
	result := make([]string, 0, 3)
	for _, definition := range indicatormodel.Catalog() {
		if definition.Access == indicatormodel.AccessAdminFeature &&
			access.canViewNational(definition.Indicator) {
			result = append(result, definition.Indicator)
		}
	}
	return result
}

func normalizeVisualizationRegions(regions regionmodel.Regions) regionmodel.Regions {
	concrete := regionmodel.AllConcreteRegions()
	if len(regions) != len(concrete) {
		return regions
	}
	seen := make(map[regionmodel.Region]struct{}, len(regions))
	for _, assigned := range regions {
		if assigned == regionmodel.Unspecified || !assigned.IsValid() {
			return regions
		}
		seen[assigned] = struct{}{}
	}
	if len(seen) != len(concrete) {
		return regions
	}
	for _, expected := range concrete {
		if _, ok := seen[expected]; !ok {
			return regions
		}
	}
	return regionmodel.Regions{regionmodel.Unspecified}
}

func replaceProtectedIndicatorYears(
	cached, live []homesvc.IndicatorYearData,
) []homesvc.IndicatorYearData {
	result := make([]homesvc.IndicatorYearData, 0, len(cached)+len(live))
	for _, value := range cached {
		definition, ok := indicatormodel.Lookup(value.Indicator)
		if ok && definition.Access == indicatormodel.AccessAdminFeature {
			continue
		}
		result = append(result, value)
	}
	return append(result, live...)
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
