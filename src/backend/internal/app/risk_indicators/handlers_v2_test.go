package riskindicators

import (
	"errors"
	"math"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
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

func TestBuildListFilterBoundsPagination(t *testing.T) {
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Username: "viewer", Regions: region.Regions{region.Astana},
	})
	filter, err := buildListFilter(ctx, &pbshared.PaginationRequest{Page: 2, Limit: 1001}, nil, nil, pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED)
	require.NoError(t, err)
	require.Equal(t, int32(2), filter.Page)
	require.Equal(t, int32(1000), filter.Limit)
	require.Equal(t, int32(1000), filter.Offset())
}

func TestBuildListFilterRejectsOffsetOverflow(t *testing.T) {
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Username: "viewer", Regions: region.Regions{region.Astana},
	})
	_, err := buildListFilter(ctx, &pbshared.PaginationRequest{Page: math.MaxInt32, Limit: 2}, nil, nil, pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED)
	require.Error(t, err)
	var got *human_error.HumanError
	require.True(t, errors.As(err, &got))
	require.Equal(t, connect.CodeInvalidArgument, got.ConnectCode())
}
