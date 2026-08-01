package handlers

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func TestResolveRequestedRegions(t *testing.T) {
	resolved, err := resolveRequestedRegions(
		region.Regions{region.Astana, region.Almaty},
		[]pbshared.Region{pbshared.Region_REGION_ALMATY},
	)
	require.NoError(t, err)
	require.Equal(t, region.Regions{region.Almaty}, resolved)

	_, err = resolveRequestedRegions(
		region.Regions{region.Astana},
		[]pbshared.Region{pbshared.Region_REGION_ALMATY},
	)
	require.Error(t, err)
}

func TestParseSortCriteriaRejectsMultipleSorts(t *testing.T) {
	_, err := ParseSortCriteria([]*pbshared.SortCriteria{
		{SortField: "ID", Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE},
		{SortField: "FIRST_ID", Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE},
	}, "test")
	require.Error(t, err)
}
