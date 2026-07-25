package riskindicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func TestBuildListFilterSortCriteria(t *testing.T) {
	t.Parallel()

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID:   1,
		Username: "admin@example.test",
		Regions:  region.Regions{region.Unspecified},
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
	})
	filter, err := buildListFilter(
		ctx,
		nil,
		nil,
		2026,
		pbshared.IndicatorStatus_INDICATOR_STATUS_IN_REVIEW,
		[]*pbshared.SortCriteria{
			{
				SortField: "IGNORED",
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
			},
			{
				SortField: "SPIKE_MONTH_SUM",
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
			},
		},
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
	)

	require.NoError(t, err)
	assert.Equal(t, "SPIKE_MONTH_SUM", filter.SortField)
	assert.True(t, filter.SortAsc)
	assert.True(t, filter.HasSort)
}

func TestBuildListFilterRegionScope(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		regions region.Regions
		want    []int32
	}{
		{
			name:    "unspecified means all regions",
			regions: region.Regions{region.Unspecified},
			want:    nil,
		},
		{
			name:    "concrete regions remain restricted",
			regions: region.Regions{region.Astana, region.Almaty},
			want:    []int32{1, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
				UserID:   1,
				Username: "admin@example.test",
				Regions:  tt.regions,
				Roles:    auth.UserRoles{auth.UserRoleAdmin},
			})

			filter, err := buildListFilter(
				ctx,
				nil,
				nil,
				2026,
				pbshared.IndicatorStatus_INDICATOR_STATUS_IN_REVIEW,
				nil,
				pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
			)

			require.NoError(t, err)
			assert.Equal(t, tt.want, filter.RegionIDs)
		})
	}
}
