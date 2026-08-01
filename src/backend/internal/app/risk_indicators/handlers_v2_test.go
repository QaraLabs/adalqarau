package riskindicators

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func TestBuildListFilterUsesCommonFilters(t *testing.T) {
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Username: "viewer", Regions: region.Regions{region.Astana},
	})
	filter, err := buildListFilter(ctx, nil, &pbshared.CommonFilters{
		Years: []int32{2025}, Regions: []pbshared.Region{pbshared.Region_REGION_ASTANA},
		Search: &pbshared.SearchFilter{CustomerBin: "123"},
	}, nil, pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS)
	require.NoError(t, err)
	require.Equal(t, []int32{2025}, filter.Years)
	require.Equal(t, []int32{int32(region.Astana)}, filter.RegionIDs)
	require.Equal(t, "123", filter.CustomerBIN)
}
