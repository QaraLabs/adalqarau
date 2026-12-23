package exports

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbanomalous "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type createUnloadServiceStub struct {
	created []export.Unload
}

func testExportRequest(page, limit, year int32) *pb.Request {
	return &pb.Request{
		Pagination:    &pbshared.PaginationRequest{Page: page, Limit: limit},
		CommonFilters: &pbshared.CommonFilters{Years: []int32{year}},
	}
}

func (s *createUnloadServiceStub) CreateUnload(_ context.Context, unload export.Unload) (int64, error) {
	s.created = append(s.created, unload)
	return 42, nil
}
func (*createUnloadServiceStub) CancelUnload(context.Context, int64, export.AccessScope) error {
	return nil
}
func (*createUnloadServiceStub) GetUnloadList(context.Context, export.AccessScope) ([]export.Unload, error) {
	return nil, nil
}
func (*createUnloadServiceStub) GetUnloadListByLogin(context.Context, string, export.AccessScope) ([]export.Unload, error) {
	return nil, nil
}
func (*createUnloadServiceStub) GetDownloadURL(context.Context, int64, export.AccessScope) (string, error) {
	return "", nil
}

func TestCreateUnloadBuildsExportFilterWithExtendedLimit(t *testing.T) {
	t.Parallel()

	svc := &createUnloadServiceStub{}
	impl := &Handler{logger: slog.New(slog.DiscardHandler), svc: svc}
	ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 1, Username: "author", Regions: region.Regions{2, 4}, Roles: auth.UserRoles{auth.UserRoleUser},
	})

	resp, err := impl.CreateUnload(ctx, connect.NewRequest(&pb.CreateUnloadRequest{
		Author: "author", Indicator: pb.Indicator_INDICATOR_CONTRACT_SUM_INCREASE,
		Request: testExportRequest(3, 4000, 2024),
	}))

	require.NoError(t, err)
	assert.Equal(t, int64(42), resp.Msg.GetUnloadId())
	require.Len(t, svc.created, 1)
	assert.Equal(t, int32(4000), svc.created[0].Request.Limit)
	assert.Equal(t, int32(8000), svc.created[0].Request.Offset)
	assert.Equal(t, region.Regions{2, 4}, svc.created[0].Request.Regions)
}

func TestCreateUnloadKeepsFetchAll(t *testing.T) {
	t.Parallel()

	svc := &createUnloadServiceStub{}
	impl := &Handler{logger: slog.New(slog.DiscardHandler), svc: svc}
	ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 1, Username: "author", Roles: auth.UserRoles{auth.UserRoleUser},
	})

	_, err := impl.CreateUnload(ctx, connect.NewRequest(&pb.CreateUnloadRequest{
		Author: "author", Indicator: pb.Indicator_INDICATOR_SUPER_DUMPING, Request: &pb.Request{IsFetchAll: true},
	}))

	require.NoError(t, err)
	require.Len(t, svc.created, 1)
	assert.True(t, svc.created[0].Request.IsFetchAll, "a request for everything must not shrink to the default page")
}

func TestBuildCreateUnloadFilterLimitBoundaries(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		requestedLimit int32
		wantLimit      int32
		wantOffset     int32
	}{
		{requestedLimit: 1000, wantLimit: 1000, wantOffset: 2000},
		{requestedLimit: 1001, wantLimit: 1001, wantOffset: 2002},
		{requestedLimit: 4000, wantLimit: 4000, wantOffset: 8000},
		{requestedLimit: 4001, wantLimit: 1000, wantOffset: 2000},
	} {
		request := &pb.CreateUnloadRequest{
			Indicator: pb.Indicator_INDICATOR_CONTRACT_SUM_INCREASE,
			Request:   testExportRequest(3, tc.requestedLimit, 2024),
		}

		filter, err := buildCreateUnloadFilter(t.Context(), slog.New(slog.DiscardHandler), request, region.Regions{7})

		require.NoError(t, err)
		assert.Equal(t, tc.wantLimit, filter.Limit)
		assert.Equal(t, tc.wantOffset, filter.Offset)
		assert.Equal(t, region.Regions{7}, filter.Regions)
	}
}

func TestBuildCreateUnloadFilterRejectsExtendedLimitOffsetOverflow(t *testing.T) {
	t.Parallel()

	request := &pb.CreateUnloadRequest{
		Indicator: pb.Indicator_INDICATOR_CONTRACT_SUM_INCREASE,
		Request:   testExportRequest(600_000, exportMaxLimit, 2024),
	}

	_, err := buildCreateUnloadFilter(t.Context(), slog.New(slog.DiscardHandler), request, region.Regions{7})
	require.Error(t, err)
	var appErr *apperror.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.CategoryInvalidArgument, appErr.Category())
	assert.Equal(t, apperror.ReasonInvalidPagination, appErr.Reason())
}

func TestBuildCreateUnloadFilterPreservesListFiltersAndSort(t *testing.T) {
	t.Parallel()

	minDeviation, maxDeviation := 25.0, 80.0
	request := &pb.CreateUnloadRequest{
		Indicator: pb.Indicator_INDICATOR_ANOMALOUS_PRICES,
		Request: &pb.Request{
			Pagination: &pbshared.PaginationRequest{Page: 1, Limit: 100},
			CommonFilters: &pbshared.CommonFilters{
				Years: []int32{2023, 2024}, Months: []int32{1, 6},
				Regions:      []pbshared.Region{pbshared.Region_REGION_AKTOBE, pbshared.Region_REGION_ATYRAU},
				TradeMethods: []string{"auction", "competition"},
				Search: &pbshared.SearchFilter{
					Customer: "customer", CustomerBin: "customer-bin",
					Supplier: "supplier", SupplierBin: "supplier-bin",
					Id: "42", ContractId: "contract-42", TenderId: "tender-42",
				},
			},
			Sort: &pbshared.SortCriteria{
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
				SortField: "ACTUAL_PRICE", SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
			},
			TruCode: "01.11", DeviationType: pbanomalous.DeviationType_DEVIATION_TYPE_OVERPRICED,
			MinDeviation: &minDeviation, MaxDeviation: &maxDeviation,
		},
	}

	filter, err := buildCreateUnloadFilter(t.Context(), slog.New(slog.DiscardHandler), request, region.Regions{region.Aktobe, region.Atyrau})

	require.NoError(t, err)
	assert.Equal(t, []int32{2023, 2024}, filter.Years)
	assert.Equal(t, []int32{1, 6}, filter.Months)
	assert.Equal(t, []string{"auction", "competition"}, filter.TradeMethods)
	assert.Equal(t, region.Regions{region.Aktobe, region.Atyrau}, filter.Regions)
	assert.Equal(t, export.SortOption{
		Customer: "customer", CustomerBIN: "customer-bin", Supplier: "supplier",
		SupplierBIN: "supplier-bin", ID: "42", ContractID: "contract-42", TenderID: "tender-42",
	}, filter.SearchText)
	assert.Equal(t, &export.SortCriteria{
		SortField: "ACTUAL_PRICE", SortOrder: export.SortOrderAscending,
		Indicator: export.SortIndicatorAnomalousPrices,
	}, filter.Sort)
	assert.Equal(t, "01.11", filter.TruCode)
	assert.Equal(t, int32(pbanomalous.DeviationType_DEVIATION_TYPE_OVERPRICED), filter.DeviationType)
	assert.Equal(t, &minDeviation, filter.MinDeviation)
	assert.Equal(t, &maxDeviation, filter.MaxDeviation)
}

func TestBuildCreateUnloadFilterCarriesSuspiciousContractFilters(t *testing.T) {
	filter, err := buildCreateUnloadFilter(t.Context(), slog.New(slog.DiscardHandler), &pb.CreateUnloadRequest{
		Indicator: pb.Indicator_INDICATOR_SUSPICIOUS_CONTRACTS,
		Request: &pb.Request{
			SuspiciousUpdatedFrom: new("2026-09-01"), SuspiciousUpdatedThrough: new("2026-09-29"),
			SuspiciousContractStatusIds: []int64{190, 290, 310},
		},
	}, region.Regions{region.Aktobe})
	require.NoError(t, err)
	location, err := time.LoadLocation("Asia/Almaty")
	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 9, 1, 0, 0, 0, 0, location), *filter.SuspiciousFromDate)
	assert.Equal(t, time.Date(2026, 9, 30, 0, 0, 0, 0, location), *filter.SuspiciousToDate)
	assert.Equal(t, []int64{190, 290, 310}, filter.SuspiciousStatusIDs)
}

func TestBuildCreateUnloadFilterRejectsInvalidSuspiciousDateRange(t *testing.T) {
	_, err := buildCreateUnloadFilter(t.Context(), slog.New(slog.DiscardHandler), &pb.CreateUnloadRequest{
		Indicator: pb.Indicator_INDICATOR_SUSPICIOUS_CONTRACTS,
		Request: &pb.Request{
			SuspiciousUpdatedFrom:    new("2026-09-30"),
			SuspiciousUpdatedThrough: new("2026-09-01"),
		},
	}, region.Regions{region.Aktobe})
	require.Error(t, err)
	var appErr *apperror.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.CategoryInvalidArgument, appErr.Category())
	assert.Equal(t, apperror.ReasonInvalidUpdateDateRange, appErr.Reason())
}

func TestBuildCreateUnloadFilterAllowsEmptyCommonFilters(t *testing.T) {
	t.Parallel()

	filter, err := buildCreateUnloadFilter(t.Context(), slog.New(slog.DiscardHandler), &pb.CreateUnloadRequest{
		Indicator: pb.Indicator_INDICATOR_ANOMALOUS_PRICES,
		Request: &pb.Request{
			Pagination:    &pbshared.PaginationRequest{Page: 1, Limit: 20},
			CommonFilters: &pbshared.CommonFilters{},
		},
	}, region.Regions{region.Aktobe})

	require.NoError(t, err)
	assert.Empty(t, filter.Years)
	assert.Equal(t, region.Regions{region.Aktobe}, filter.Regions)
}

func TestBuildCreateUnloadFilterKeepsExportSortAndRegionPolicy(t *testing.T) {
	t.Parallel()

	contractSumIncrease := pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE
	tests := []struct {
		name         string
		allowed      region.Regions
		request      *pb.Request
		wantCategory apperror.Category
		wantReason   apperror.Reason
	}{
		{
			name:         "field outside the allow-list",
			allowed:      region.Regions{region.Aktobe},
			request:      &pb.Request{Sort: &pbshared.SortCriteria{SortField: "password", Indicator: contractSumIncrease}},
			wantCategory: apperror.CategoryInvalidArgument,
			wantReason:   apperror.ReasonInvalidRequest,
		},
		{
			name:         "empty sort field",
			allowed:      region.Regions{region.Aktobe},
			request:      &pb.Request{Sort: &pbshared.SortCriteria{Indicator: contractSumIncrease}},
			wantCategory: apperror.CategoryInvalidArgument,
			wantReason:   apperror.ReasonInvalidSort,
		},
		{
			name:    "region outside access",
			allowed: region.Regions{region.Aktobe},
			request: &pb.Request{CommonFilters: &pbshared.CommonFilters{
				Regions: []pbshared.Region{pbshared.Region_REGION_ALMATY},
			}},
			wantCategory: apperror.CategoryPermissionDenied,
			wantReason:   apperror.ReasonRegionsAccessDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := buildCreateUnloadFilter(t.Context(), slog.New(slog.DiscardHandler), &pb.CreateUnloadRequest{
				Indicator: pb.Indicator_INDICATOR_CONTRACT_SUM_INCREASE, Request: tt.request,
			}, tt.allowed)

			var appErr *apperror.Error
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, tt.wantCategory, appErr.Category())
			assert.Equal(t, tt.wantReason, appErr.Reason())
		})
	}
}

func TestCreateUnloadAllowsViewerToExportNewIndicatorAndRejectsAuthorMismatch(t *testing.T) {
	t.Parallel()

	validRequest := func() *connect.Request[pb.CreateUnloadRequest] {
		return connect.NewRequest(&pb.CreateUnloadRequest{
			Author: "author", Indicator: pb.Indicator_INDICATOR_DIRECT_AWARD_CONCENTRATION,
			Request: testExportRequest(1, 20, 2024),
		})
	}

	svc := &createUnloadServiceStub{}
	impl := &Handler{logger: slog.New(slog.DiscardHandler), svc: svc}
	viewerCtx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 1, Username: "author", Roles: auth.UserRoles{auth.UserRoleViewer},
	})
	_, err := impl.CreateUnload(viewerCtx, validRequest())
	require.NoError(t, err)
	require.Len(t, svc.created, 1)

	mismatchCtx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 1, Username: "other", Roles: auth.UserRoles{auth.UserRoleUser},
	})
	_, err = impl.CreateUnload(mismatchCtx, validRequest())
	require.Error(t, err)
	assert.Len(t, svc.created, 1)
}

func TestFragmentationExportPreservesExactID(t *testing.T) {
	filter, err := buildCreateUnloadFilter(t.Context(), slog.New(slog.DiscardHandler), &pb.CreateUnloadRequest{
		Indicator: pb.Indicator_INDICATOR_CONTRACT_FRAGMENTATION,
		Request:   &pb.Request{ExactId: new(int64(4479)), Pagination: &pbshared.PaginationRequest{Page: 1, Limit: 20}},
	}, region.Regions{region.Aktobe})
	require.NoError(t, err)
	require.Equal(t, new(int64(4479)), filter.ExactID)
}

func TestBuildCreateUnloadFilterAppliesTheListSortToTheExportedIndicator(t *testing.T) {
	t.Parallel()

	// The web client numbers the sort by the exported indicator, and the
	// contract queue sends the sort of all indicators, so the sort of a request
	// cannot be matched by its own number.
	for _, tc := range []struct {
		indicator pb.Indicator
		sort      pbshared.SortIndicator
		field     string
		want      string
	}{
		{pb.Indicator_INDICATOR_SUPER_DUMPING, 4, "TOTAL_PLANNED_SUM", "dc.total_planned_sum ASC NULLS LAST"},
		{pb.Indicator_INDICATOR_MINIMAL_DUMPING, 5, "TOTAL_CONTRACT_SUM", "mdc.total_contract_sum ASC NULLS LAST"},
		{pb.Indicator_INDICATOR_JOINT_BIDDERS, 6, "JOINT_TENDER_COUNT", "jb.joint_tender_count ASC NULLS LAST"},
		{pb.Indicator_INDICATOR_ANOMALOUS_PRICES, 7, "ACTUAL_PRICE", "ACTUAL_PRICE ASC NULLS LAST"},
		{pb.Indicator_INDICATOR_CONTRACT_FRAGMENTATION, 8, "COUNT", "cf.contract_count ASC NULLS LAST"},
		{pb.Indicator_INDICATOR_SEASONAL_YEAR_END_SPIKE, 9, "SPIKE_RATIO", "SPIKE_RATIO ASC NULLS LAST"},
		{pb.Indicator_INDICATOR_DUPLICATE_PLAN_COSTS, 10, "YEAR", "YEAR ASC NULLS LAST"},
		{pb.Indicator_INDICATOR_UNIT_QUANTITY_ANOMALIES, 11, "ZSCORE", "ZSCORE ASC NULLS LAST"},
		{pb.Indicator_INDICATOR_SUSPICIOUS_CONTRACTS, pbshared.SortIndicator_SORT_INDICATOR_ALL, "contractSum", "contractSum ASC NULLS LAST"},
		{pb.Indicator_INDICATOR_CONTRACT_SUM_INCREASE, pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE, "ID", "cd.id ASC NULLS LAST"},
	} {
		t.Run(tc.indicator.String(), func(t *testing.T) {
			t.Parallel()

			filter, err := buildCreateUnloadFilter(t.Context(), slog.New(slog.DiscardHandler), &pb.CreateUnloadRequest{
				Indicator: tc.indicator,
				Request: &pb.Request{Sort: &pbshared.SortCriteria{
					Indicator: tc.sort, SortField: tc.field, SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				}},
			}, region.Regions{region.Aktobe})

			require.NoError(t, err)
			assert.Equal(t, []string{tc.want}, filter.SortCriteria)
			require.NotNil(t, filter.Sort)
			assert.Equal(t, export.SortIndicator(unloadSortIndicator(tc.indicator)), filter.Sort.Indicator)
		})
	}
}

func TestRiskExportsKeepEverySortOfTheirList(t *testing.T) {
	t.Parallel()

	roadmap := []string{"ID", "YEAR", "REGION", "AMOUNT", "SHARE", "COUNT"}
	for indicator, fields := range map[pb.Indicator][]string{
		pb.Indicator_INDICATOR_SEASONAL_YEAR_END_SPIKE:      {"ID", "SPIKE_MONTH_SUM", "AVERAGE_MONTH_SUM", "SPIKE_RATIO", "CONTRACT_COUNT", "YEAR", "REGION"},
		pb.Indicator_INDICATOR_DUPLICATE_PLAN_COSTS:         {"ID", "REF_ENSTRU_CODE", "DUPLICATE_PRICE", "DUPLICATE_COUNT", "DUPLICATE_SUM", "YEAR", "REGION"},
		pb.Indicator_INDICATOR_UNIT_QUANTITY_ANOMALIES:      {"ID", "REF_ENSTRU_CODE", "QUANTITY", "UNIT_PRICE", "GROUP_AVG_UNIT_PRICE", "ZSCORE", "GROUP_SIZE", "YEAR", "REGION"},
		pb.Indicator_INDICATOR_DIRECT_AWARD_CONCENTRATION:   roadmap,
		pb.Indicator_INDICATOR_REPEATED_NEED:                roadmap,
		pb.Indicator_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION: roadmap,
		pb.Indicator_INDICATOR_PAYMENT_WITHOUT_ACT:          roadmap,
		pb.Indicator_INDICATOR_SHARED_SUPPLIER_CONTACTS:     roadmap,
	} {
		for _, field := range fields {
			t.Run(indicator.String()+"/"+field, func(t *testing.T) {
				t.Parallel()

				request, err := buildCreateUnloadFilter(t.Context(), slog.New(slog.DiscardHandler), &pb.CreateUnloadRequest{
					Indicator: indicator,
					Request: &pb.Request{Sort: &pbshared.SortCriteria{
						Indicator: unloadSortIndicator(indicator), SortField: field, SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					}},
				}, region.Regions{region.Aktobe})
				require.NoError(t, err)

				filter := riskExportFilter(request)
				assert.Equal(t, new(field), filter.SortField)
				assert.Equal(t, new(true), filter.SortAsc)
			})
		}
	}
}

func TestCreateUnloadRejectsSearchThatNamesNoContract(t *testing.T) {
	t.Parallel()

	svc := &createUnloadServiceStub{}
	impl := &Handler{logger: slog.New(slog.DiscardHandler), svc: svc}
	ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 1, Username: "author", Roles: auth.UserRoles{auth.UserRoleUser},
	})

	_, err := impl.CreateUnload(ctx, connect.NewRequest(&pb.CreateUnloadRequest{
		Author: "author", Indicator: pb.Indicator_INDICATOR_SUSPICIOUS_CONTRACTS,
		Request: &pb.Request{IsFetchAll: true, CommonFilters: &pbshared.CommonFilters{
			Search: &pbshared.SearchFilter{ContractId: "21-345"},
		}},
	}))

	var appErr *apperror.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ReasonInvalidContractID, appErr.Reason())
	assert.Empty(t, svc.created)
}

func TestCreateUnloadCarriesTheReviewLevelOfTheList(t *testing.T) {
	t.Parallel()

	ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 1, Username: "author", Roles: auth.UserRoles{auth.UserRoleUser},
	})
	create := func(level string) (*createUnloadServiceStub, error) {
		svc := &createUnloadServiceStub{}
		impl := &Handler{logger: slog.New(slog.DiscardHandler), svc: svc}
		_, err := impl.CreateUnload(ctx, connect.NewRequest(&pb.CreateUnloadRequest{
			Author: "author", Indicator: pb.Indicator_INDICATOR_SUSPICIOUS_CONTRACTS,
			Request: &pb.Request{IsFetchAll: true, SuspiciousPriorityLevel: &level},
		}))
		return svc, err
	}

	svc, err := create("LOW")
	require.NoError(t, err)
	require.Len(t, svc.created, 1)
	assert.Equal(t, "low", suspiciousExportFilter(svc.created[0].Request).RiskLevel)
	assert.Equal(t, "low", requestToProto(svc.created[0].Request).GetSuspiciousPriorityLevel())

	svc, err = create("critical")
	var appErr *apperror.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ReasonInvalidFilter, appErr.Reason())
	assert.Empty(t, svc.created)
}
