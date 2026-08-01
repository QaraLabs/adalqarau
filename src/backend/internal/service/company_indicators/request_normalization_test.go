package companyindicators

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeIndicatorDetailsRequest(t *testing.T) {
	t.Parallel()

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Roles: auth.UserRoles{auth.UserRoleAdmin},
	})
	indicator := pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE
	normalized, err := normalizeIndicatorDetailsRequest(ctx, &pb.GetCompanyIndicatorsRequest{
		Bin:           "123",
		CommonFilters: &pbshared.CommonFilters{Years: []int32{2024}},
		Pagination:    &pbshared.PaginationRequest{Page: 3, Limit: 25},
		IndicatorType: &indicator,
	})

	require.NoError(t, err)
	assert.Equal(t, "123", normalized.bin)
	assert.Equal(t, int32(2024), normalized.year)
	assert.Equal(t, int32(3), normalized.page)
	assert.Equal(t, int32(25), normalized.limit)
	require.NotNil(t, normalized.indicatorType)
	assert.Equal(t, pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE, *normalized.indicatorType)
}

func TestNormalizeIndicatorDetailsRequestAcceptsPublishedIndicator(t *testing.T) {
	t.Parallel()

	indicator := pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE
	normalized, err := normalizeIndicatorDetailsRequest(t.Context(), &pb.GetCompanyIndicatorsRequest{
		Bin:           "123",
		CommonFilters: &pbshared.CommonFilters{Years: []int32{2024}},
		IndicatorType: &indicator,
	})

	require.NoError(t, err)
	require.NotNil(t, normalized.indicatorType)
	assert.Equal(t, indicator, *normalized.indicatorType)
}
