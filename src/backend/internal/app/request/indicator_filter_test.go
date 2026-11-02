package request

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

const contractSumIncrease = pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE

func authenticated(t *testing.T, regions region.Regions) context.Context {
	t.Helper()
	return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{Username: "tester", Regions: regions})
}

func TestIndicatorFilter(t *testing.T) {
	t.Parallel()

	defaultSort := []string{
		"CASE WHEN cd.customer_bin IS NULL OR TRIM(cd.customer_bin) = '' OR cd.supplier_bin IS NULL OR TRIM(cd.supplier_bin) = '' THEN 1 ELSE 0 END ASC NULLS LAST",
		"cd.last_contract_sum DESC NULLS LAST",
	}
	astana := region.Regions{region.Astana}

	tests := []struct {
		name string
		req  FilterRequest
		want export.GetIndicatorFilter
	}{
		{
			name: "valid filter with all parameters",
			req: FilterRequest{
				Pagination: &pbshared.PaginationRequest{Page: 2, Limit: 15},
				Sort: &pbshared.SortCriteria{
					SortField: "ID", SortOrder: pbshared.SortOrder_SORT_ORDER_DESC, Indicator: contractSumIncrease,
				},
				CommonFilters: &pbshared.CommonFilters{
					Years: []int32{2023, 2024}, Months: []int32{3}, TradeMethods: []string{"online", "tender"},
					Regions: []pbshared.Region{pbshared.Region_REGION_ASTANA},
					Search:  &pbshared.SearchFilter{Customer: "test"},
				},
				Indicator:  contractSumIncrease,
				FilterBINs: []string{"1"}, ParticipantCount: 3, MinimumJointTenderCount: 4, TruCode: "17",
			},
			want: export.GetIndicatorFilter{
				Page: 2, Limit: 15, Offset: 15,
				SortCriteria: []string{"cd.id DESC NULLS LAST"},
				SearchText:   export.SortOption{Customer: "test"},
				Regions:      astana,
				Years:        []int32{2023, 2024}, Months: []int32{3}, TradeMethods: []string{"online", "tender"},
				FilterBINs: []string{"1"}, ParticipantCount: 3, MinimumJointTenderCount: 4, TruCode: "17",
			},
		},
		{
			name: "missing pagination uses the defaults",
			req:  FilterRequest{Indicator: contractSumIncrease},
			want: export.GetIndicatorFilter{Page: 1, Limit: 20, SortCriteria: defaultSort, Regions: astana},
		},
		{
			name: "page less than 1 defaults to 1",
			req:  FilterRequest{Pagination: &pbshared.PaginationRequest{Limit: 10}, Indicator: contractSumIncrease},
			want: export.GetIndicatorFilter{Page: 1, Limit: 10, SortCriteria: defaultSort, Regions: astana},
		},
		{
			name: "negative page and limit use the defaults",
			req:  FilterRequest{Pagination: &pbshared.PaginationRequest{Page: -1, Limit: -1}, Indicator: contractSumIncrease},
			want: export.GetIndicatorFilter{Page: 1, Limit: 20, SortCriteria: defaultSort, Regions: astana},
		},
		{
			name: "limit is capped",
			req:  FilterRequest{Pagination: &pbshared.PaginationRequest{Page: -1, Limit: 2000}, Indicator: contractSumIncrease},
			want: export.GetIndicatorFilter{Page: 1, Limit: 1000, SortCriteria: defaultSort, Regions: astana},
		},
		{
			name: "indicator without a default sort",
			req: FilterRequest{
				Pagination: &pbshared.PaginationRequest{Page: 1},
				Indicator:  pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			},
			want: export.GetIndicatorFilter{Page: 1, Limit: 20, Regions: astana},
		},
		{
			name: "stable ID ascending sort order",
			req: FilterRequest{
				Pagination: &pbshared.PaginationRequest{Page: 1, Limit: 10},
				Sort: &pbshared.SortCriteria{
					SortField: "ID", SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
				},
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
			},
			want: export.GetIndicatorFilter{Page: 1, Limit: 10, SortCriteria: []string{"pc.id ASC NULLS LAST"}, Regions: astana},
		},
		{
			name: "sort for another indicator falls back to the default",
			req: FilterRequest{
				Sort: &pbshared.SortCriteria{
					SortField: "ID", Indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
				},
				Indicator: contractSumIncrease,
			},
			want: export.GetIndicatorFilter{Page: 1, Limit: 20, SortCriteria: defaultSort, Regions: astana},
		},
		{
			name: "non-positive joint bidder options are ignored",
			req:  FilterRequest{ParticipantCount: -1, MinimumJointTenderCount: -1, Indicator: contractSumIncrease},
			want: export.GetIndicatorFilter{Page: 1, Limit: 20, SortCriteria: defaultSort, Regions: astana},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := authenticated(t, astana)

			got, err := IndicatorFilter(ctx, tt.req)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIndicatorFilterRegionsComeFromTheContext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		allowed   region.Regions
		requested []pbshared.Region
		want      region.Regions
		wantError apperror.Reason
	}{
		{
			name:      "requested region within access",
			allowed:   region.Regions{region.Astana, region.Almaty},
			requested: []pbshared.Region{pbshared.Region_REGION_ALMATY},
			want:      region.Regions{region.Almaty},
		},
		{
			name:    "no request uses the assigned regions",
			allowed: region.Regions{region.Astana, region.Almaty},
			want:    region.Regions{region.Astana, region.Almaty},
		},
		{
			name:      "requested region outside access is refused",
			allowed:   region.Regions{region.Astana},
			requested: []pbshared.Region{pbshared.Region_REGION_ALMATY},
			wantError: apperror.ReasonRegionAccessDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := authenticated(t, tt.allowed)

			got, err := IndicatorFilter(ctx, FilterRequest{
				CommonFilters: &pbshared.CommonFilters{Regions: tt.requested},
				Indicator:     contractSumIncrease,
			})

			if tt.wantError != "" {
				assertAppError(t, err, apperror.CategoryInvalidArgument, tt.wantError)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Regions)
		})
	}
}

func TestIndicatorFilterRequiresContextUnlessPublic(t *testing.T) {
	t.Parallel()

	_, err := IndicatorFilter(t.Context(), FilterRequest{Indicator: contractSumIncrease})
	assertAppError(t, err, apperror.CategoryInternal, apperror.ReasonRequestContextFailed)

	got, err := IndicatorFilter(MarkPublicRequest(t.Context()), FilterRequest{Indicator: contractSumIncrease})
	require.NoError(t, err)
	assert.Equal(t, PublicContextInfo().Regions, got.Regions)
}

func TestIndicatorFilterRejectsBadSort(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sort *pbshared.SortCriteria
		want apperror.Reason
	}{
		{
			name: "field outside the allow-list",
			sort: &pbshared.SortCriteria{SortField: "password", Indicator: contractSumIncrease},
			want: apperror.ReasonUnsupportedSortField,
		},
		{
			name: "empty field",
			sort: &pbshared.SortCriteria{Indicator: contractSumIncrease},
			want: apperror.ReasonInvalidSort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := authenticated(t, region.Regions{region.Astana})

			_, err := IndicatorFilter(ctx, FilterRequest{Sort: tt.sort, Indicator: contractSumIncrease})

			assertAppError(t, err, apperror.CategoryInvalidArgument, tt.want)
		})
	}
}

func TestIndicatorFilterRejectsPaginationOverflow(t *testing.T) {
	t.Parallel()

	ctx := authenticated(t, region.Regions{region.Astana})

	_, err := IndicatorFilter(ctx, FilterRequest{
		Pagination: &pbshared.PaginationRequest{Page: math.MaxInt32, Limit: 1000},
		Indicator:  contractSumIncrease,
	})

	assertAppError(t, err, apperror.CategoryInvalidArgument, apperror.ReasonInvalidRequest)
}

func TestIndicatorFilterChecksEveryYearOfAPublicRequest(t *testing.T) {
	t.Parallel()

	currentYear := int32(time.Now().Year())
	const refused = apperror.ReasonPublicYearsRestricted

	tests := []struct {
		name      string
		years     []int32
		wantError apperror.Reason
	}{
		{name: "no years"},
		{name: "years in range", years: []int32{2016, currentYear}},
		{name: "non-positive year is not checked", years: []int32{0, -1}},
		{name: "first year too old", years: []int32{2015, 2020}, wantError: refused},
		{name: "later year too old", years: []int32{2020, 2015}, wantError: refused},
		{name: "later year in the future", years: []int32{2020, currentYear + 1}, wantError: refused},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := IndicatorFilter(MarkPublicRequest(t.Context()), FilterRequest{
				CommonFilters: &pbshared.CommonFilters{Years: tt.years},
				Indicator:     contractSumIncrease,
			})

			if tt.wantError != "" {
				assertAppError(t, err, apperror.CategoryPermissionDenied, tt.wantError)
				return
			}
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.years, got.Years)
		})
	}
}

func TestIndicatorFilterLeavesAuthenticatedYearsUnchecked(t *testing.T) {
	t.Parallel()

	ctx := authenticated(t, region.Regions{region.Astana})

	got, err := IndicatorFilter(ctx, FilterRequest{
		CommonFilters: &pbshared.CommonFilters{Years: []int32{1990, 2020}},
		Indicator:     contractSumIncrease,
	})

	require.NoError(t, err)
	assert.Equal(t, []int32{1990, 2020}, got.Years)
}

func assertAppError(t *testing.T, err error, category apperror.Category, reason apperror.Reason) {
	t.Helper()
	var appErr *apperror.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, category, appErr.Category())
	assert.Equal(t, reason, appErr.Reason())
}

type listerStub struct {
	err     error
	updated *time.Time
}

func (l listerStub) List(context.Context, export.GetIndicatorFilter) ([]int, int64, error) {
	return nil, 0, l.err
}

func (l listerStub) GetLastUpdatedAt(context.Context) (*time.Time, error) { return l.updated, nil }

func TestListIndicatorIsEmptyBeforeTheFirstBuild(t *testing.T) {
	t.Parallel()
	ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 1, Username: "user", Regions: region.Regions{region.Astana},
	})

	page, err := ListIndicator[int](ctx, slog.New(slog.DiscardHandler), listerStub{
		err: fmt.Errorf("list: %w", apperror.ErrAnalyticsNotBuilt),
	}, FilterRequest{})

	require.NoError(t, err)
	assert.Empty(t, page.Items)
	assert.NotNil(t, page.Items, "an empty list, not a missing one")
	assert.Nil(t, page.LastUpdated, "no freshness tells it from a list a build found empty")

	_, err = ListIndicator[int](ctx, slog.New(slog.DiscardHandler), listerStub{err: errors.New("unavailable")}, FilterRequest{})
	require.Error(t, err, "any other failure stays a failure")
}
