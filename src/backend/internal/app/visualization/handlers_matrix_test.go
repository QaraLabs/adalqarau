package visualization

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	homemocks "github.com/QaraLabs/adalqarau/src/backend/internal/service/home/mocks"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

var _publicVisualizationIndicatorIDs = []string{
	"CONTRACT_SUM_INCREASE",
	"SUPER_DUMPING",
	"MINIMAL_DUMPING",
	"ACCELERATED_PAYMENTS",
	"ANOMALOUS_PRICES",
	"CONTRACT_FRAGMENTATION",
	"PARTNERSHIP_INTENSITY",
	"JOINT_BIDDERS",
}

var _protectedVisualizationIndicatorIDs = []string{
	"SEASONAL_YEAR_END_SPIKE",
	"DUPLICATE_PLAN_COSTS",
	"UNIT_QUANTITY_ANOMALIES",
	"DIRECT_AWARD_CONCENTRATION",
	"REPEATED_NEED",
	"MULTI_SUPPLIER_FRAGMENTATION",
	"PAYMENT_WITHOUT_ACT",
	"SHARED_SUPPLIER_CONTACTS",
	"ANOMALOUS_PREPAYMENT",
}

type visualizationAccessStub struct {
	accessible map[string]bool
	err        error
	calls      atomic.Int32
}

func (s *visualizationAccessStub) AccessibleIndicators(
	context.Context,
) (map[string]bool, error) {
	s.calls.Add(1)
	return s.accessible, s.err
}

type visualizationSlices struct {
	byYear              *pb.GetIndicatorsByYearResponse
	byRegion            *pb.GetIndicatorsByRegionResponse
	astanaTrend         *pb.GetRegionalTrendsResponse
	almatyTrend         *pb.GetRegionalTrendsResponse
	accessChecks        int32
	protectedYearChecks int32
}

type visualizationRepository struct {
	*homemocks.RepositoryMock
	protectedYearChecks atomic.Int32
}

func (r *visualizationRepository) GetProtectedIndicatorsByYear(
	_ context.Context,
	fromYear, toYear int32,
	allowedIndicatorIDs []string,
) ([]homerepo.IndicatorYearData, error) {
	r.protectedYearChecks.Add(1)
	allowed := make(map[string]bool, len(allowedIndicatorIDs))
	for _, indicatorID := range allowedIndicatorIDs {
		allowed[indicatorID] = true
	}
	result := make([]homerepo.IndicatorYearData, 0, len(allowed))
	for _, item := range fixtureIndicatorYears() {
		if allowed[item.Indicator] && item.Years[0].Year >= fromYear && item.Years[0].Year <= toYear {
			result = append(result, item)
		}
	}
	return result, nil
}

func TestVisualizationHandlersEnforceExactRoleFlagAndRegionMatrix(t *testing.T) {
	t.Parallel()

	allIDs := append(append([]string(nil), _publicVisualizationIndicatorIDs...),
		_protectedVisualizationIndicatorIDs...)
	tests := []struct {
		name                    string
		roles                   auth.UserRoles
		regions                 region.Regions
		accessible              map[string]bool
		wantNational            []string
		wantAstana              []string
		wantAlmaty              []string
		wantAccessChecks        int32
		wantProtectedYearChecks int32
	}{
		{
			name:                    "unrestricted admin with all flags",
			roles:                   auth.UserRoles{auth.UserRoleAdmin},
			regions:                 region.Regions{region.Unspecified},
			accessible:              allProtectedVisualizationFlags(),
			wantNational:            allIDs,
			wantAstana:              allIDs,
			wantAlmaty:              allIDs,
			wantAccessChecks:        4,
			wantProtectedYearChecks: 1,
		},
		{
			name:                    "explicit full region list grants national access",
			roles:                   auth.UserRoles{auth.UserRoleAdmin},
			regions:                 region.AllConcreteRegions(),
			accessible:              allProtectedVisualizationFlags(),
			wantNational:            allIDs,
			wantAstana:              allIDs,
			wantAlmaty:              allIDs,
			wantAccessChecks:        4,
			wantProtectedYearChecks: 1,
		},
		{
			name:             "unrestricted admin without flags",
			roles:            auth.UserRoles{auth.UserRoleAdmin},
			regions:          region.Regions{region.Unspecified},
			accessible:       map[string]bool{},
			wantNational:     _publicVisualizationIndicatorIDs,
			wantAstana:       _publicVisualizationIndicatorIDs,
			wantAlmaty:       _publicVisualizationIndicatorIDs,
			wantAccessChecks: 4,
		},
		{
			name:    "explicit false flags",
			roles:   auth.UserRoles{auth.UserRoleAdmin},
			regions: region.Regions{region.Unspecified},
			accessible: map[string]bool{
				"seasonal_year_end_spike": false,
				"duplicate_plan_costs":    false,
				"unit_quantity_anomalies": false,
			},
			wantNational:     _publicVisualizationIndicatorIDs,
			wantAstana:       _publicVisualizationIndicatorIDs,
			wantAlmaty:       _publicVisualizationIndicatorIDs,
			wantAccessChecks: 4,
		},
		{
			name:         "non-admin ignores supplied flags",
			roles:        auth.UserRoles{auth.UserRoleUser},
			regions:      region.Regions{region.Unspecified},
			accessible:   allProtectedVisualizationFlags(),
			wantNational: _publicVisualizationIndicatorIDs,
			wantAstana:   _publicVisualizationIndicatorIDs,
			wantAlmaty:   _publicVisualizationIndicatorIDs,
		},
		{
			name:             "Astana scoped admin",
			roles:            auth.UserRoles{auth.UserRoleAdmin},
			regions:          region.Regions{region.Astana},
			accessible:       allProtectedVisualizationFlags(),
			wantNational:     _publicVisualizationIndicatorIDs,
			wantAstana:       allIDs,
			wantAlmaty:       _publicVisualizationIndicatorIDs,
			wantAccessChecks: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context_info.SetContextInfo(context.Background(), context_info.ContextInfo{
				UserID: 1, Username: "visualization-test", Roles: tt.roles, Regions: tt.regions,
			})
			slices := runVisualizationSlices(t, ctx, tt.accessible)

			assertIndicatorYears(t, slices.byYear.GetIndicators(), tt.wantNational)
			assertRegionIndicators(t, slices.byRegion.GetRegions(), int32(region.Astana), tt.wantAstana)
			assertRegionIndicators(t, slices.byRegion.GetRegions(), int32(region.Almaty), tt.wantAlmaty)
			assertIndicatorYears(t, slices.astanaTrend.GetIndicators(), tt.wantAstana)
			assertIndicatorYears(t, slices.almatyTrend.GetIndicators(), tt.wantAlmaty)
			assert.Equal(t, tt.wantAccessChecks, slices.accessChecks)
			assert.Equal(t, tt.wantProtectedYearChecks, slices.protectedYearChecks)
		})
	}
}

func TestVisualizationHandlersAnonymousContextReceivesOnlyExplicitPublicCatalog(t *testing.T) {
	t.Parallel()

	slices := runVisualizationSlices(t, context.Background(), allProtectedVisualizationFlags())

	assertIndicatorYears(t, slices.byYear.GetIndicators(), _publicVisualizationIndicatorIDs)
	assertRegionIndicators(
		t,
		slices.byRegion.GetRegions(),
		int32(region.Astana),
		_publicVisualizationIndicatorIDs,
	)
	assertIndicatorYears(t, slices.astanaTrend.GetIndicators(), _publicVisualizationIndicatorIDs)
	assert.Zero(t, slices.accessChecks)
}

func TestVisualizationHandlersFailClosedBeforeRepositoryWhenAccessLookupFails(t *testing.T) {
	t.Parallel()

	repo := homemocks.NewRepositoryMock(t)
	access := &visualizationAccessStub{err: errors.New("access unavailable")}
	implementation := NewVisualizationServiceServer(homesvc.NewService(repo, nil), access)
	ctx := context_info.SetContextInfo(context.Background(), context_info.ContextInfo{
		UserID: 1, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin},
		Regions: region.Regions{region.Unspecified},
	})
	year := int32(2025)

	requests := []struct {
		name string
		call func() error
	}{
		{
			name: "by year",
			call: func() error {
				_, err := implementation.GetIndicatorsByYear(
					ctx,
					connect.NewRequest(&pb.GetIndicatorsByYearRequest{FromYear: year, ToYear: year}),
				)
				return err
			},
		},
		{
			name: "by region",
			call: func() error {
				_, err := implementation.GetIndicatorsByRegion(
					ctx,
					connect.NewRequest(&pb.GetIndicatorsByRegionRequest{Year: &year}),
				)
				return err
			},
		},
		{
			name: "regional trends",
			call: func() error {
				_, err := implementation.GetRegionalTrends(
					ctx,
					connect.NewRequest(&pb.GetRegionalTrendsRequest{
						RegionId: int32(region.Astana), FromYear: year, ToYear: year,
					}),
				)
				return err
			},
		},
	}

	for _, request := range requests {
		t.Run(request.name, func(t *testing.T) {
			require.Error(t, request.call())
		})
	}
	assert.Equal(t, int32(len(requests)), access.calls.Load())
}

func runVisualizationSlices(
	t *testing.T,
	ctx context.Context,
	accessible map[string]bool,
) visualizationSlices {
	t.Helper()

	repoMock := homemocks.NewRepositoryMock(t)
	repo := &visualizationRepository{RepositoryMock: repoMock}
	repo.GetIndicatorsByYearMock.Set(
		func(context.Context, int32, int32) ([]homerepo.IndicatorYearData, error) {
			result := make([]homerepo.IndicatorYearData, 0, len(_publicVisualizationIndicatorIDs)+1)
			for _, item := range fixtureIndicatorYears() {
				if item.Indicator == "FUTURE_UNCLASSIFIED_INDICATOR" {
					result = append(result, item)
					continue
				}
				for _, publicID := range _publicVisualizationIndicatorIDs {
					if item.Indicator == publicID {
						result = append(result, item)
						break
					}
				}
			}
			return result, nil
		},
	)
	repo.GetIndicatorsByRegionMock.Set(
		func(context.Context, *int32) ([]homerepo.RegionIndicatorData, error) {
			return fixtureRegionIndicators(), nil
		},
	)
	repo.GetIndicatorsByYearAndRegionMock.Set(
		func(_ context.Context, regionID, _, _ int32) (*homerepo.RegionalTrendsResult, error) {
			return &homerepo.RegionalTrendsResult{
				RegionID: regionID, RegionName: region.NameByID(regionID),
				Indicators: fixtureIndicatorYears(),
			}, nil
		},
	)
	repo.GetAnalyticsLastUpdatedAtMock.Set(
		func(context.Context) (*time.Time, error) { return nil, nil },
	)

	access := &visualizationAccessStub{accessible: accessible}
	implementation := NewVisualizationServiceServer(homesvc.NewService(repo, nil), access)
	year := int32(2025)

	byYear, err := implementation.GetIndicatorsByYear(
		ctx,
		connect.NewRequest(&pb.GetIndicatorsByYearRequest{FromYear: year, ToYear: year}),
	)
	require.NoError(t, err)
	byRegion, err := implementation.GetIndicatorsByRegion(
		ctx,
		connect.NewRequest(&pb.GetIndicatorsByRegionRequest{Year: &year}),
	)
	require.NoError(t, err)
	astanaTrend, err := implementation.GetRegionalTrends(
		ctx,
		connect.NewRequest(&pb.GetRegionalTrendsRequest{
			RegionId: int32(region.Astana), FromYear: year, ToYear: year,
		}),
	)
	require.NoError(t, err)
	almatyTrend, err := implementation.GetRegionalTrends(
		ctx,
		connect.NewRequest(&pb.GetRegionalTrendsRequest{
			RegionId: int32(region.Almaty), FromYear: year, ToYear: year,
		}),
	)
	require.NoError(t, err)

	return visualizationSlices{
		byYear: byYear.Msg, byRegion: byRegion.Msg,
		astanaTrend: astanaTrend.Msg, almatyTrend: almatyTrend.Msg,
		accessChecks: access.calls.Load(), protectedYearChecks: repo.protectedYearChecks.Load(),
	}
}

func fixtureIndicatorSummaries() []homerepo.IndicatorSummary {
	ids := append(append([]string(nil), _publicVisualizationIndicatorIDs...),
		_protectedVisualizationIndicatorIDs...)
	ids = append(ids, "FUTURE_UNCLASSIFIED_INDICATOR")
	result := make([]homerepo.IndicatorSummary, 0, len(ids))
	for index, id := range ids {
		value := int64(index + 1)
		if id == "FUTURE_UNCLASSIFIED_INDICATOR" {
			value = 10_000
		}
		result = append(result, homerepo.IndicatorSummary{
			Indicator: id,
			Label:     "label:" + id,
			Total:     value,
		})
	}
	return result
}

func fixtureIndicatorYears() []homerepo.IndicatorYearData {
	result := make([]homerepo.IndicatorYearData, 0, len(fixtureIndicatorSummaries()))
	for index, summary := range fixtureIndicatorSummaries() {
		result = append(result, homerepo.IndicatorYearData{
			Indicator: summary.Indicator,
			Label:     summary.Label,
			Years: []homerepo.YearCount{
				{Year: 2025, Count: int64(index + 1)},
			},
		})
	}
	return result
}

func fixtureRegionIndicators() []homerepo.RegionIndicatorData {
	regionIDs := []region.Region{region.Astana, region.Almaty}
	result := make([]homerepo.RegionIndicatorData, 0, len(regionIDs))
	for _, regionID := range regionIDs {
		indicators := make([]homerepo.IndicatorCount, 0, len(fixtureIndicatorSummaries()))
		for index, summary := range fixtureIndicatorSummaries() {
			indicators = append(indicators, homerepo.IndicatorCount{
				Indicator: summary.Indicator, Label: summary.Label, Count: int64(index + 1),
			})
		}
		result = append(result, homerepo.RegionIndicatorData{
			RegionID: int32(regionID), RegionName: regionID.String(), Indicators: indicators,
		})
	}
	return result
}

func allProtectedVisualizationFlags() map[string]bool {
	return map[string]bool{
		"seasonal_year_end_spike":      true,
		"duplicate_plan_costs":         true,
		"unit_quantity_anomalies":      true,
		"direct_award_concentration":   true,
		"repeated_need":                true,
		"multi_supplier_fragmentation": true,
		"payment_without_act":          true,
		"shared_supplier_contacts":     true,
		"anomalous_prepayment":         true,
	}
}

func assertIndicatorYears(
	t *testing.T,
	indicators []*pb.IndicatorYearData,
	wantIDs []string,
) {
	t.Helper()
	gotIDs := make([]string, 0, len(indicators))
	for _, item := range indicators {
		gotIDs = append(gotIDs, item.GetIndicator())
		assert.Equal(t, "label:"+item.GetIndicator(), item.GetLabel())
	}
	assert.Equal(t, wantIDs, gotIDs)
}

func assertRegionIndicators(
	t *testing.T,
	regions []*pb.RegionIndicatorData,
	regionID int32,
	wantIDs []string,
) {
	t.Helper()
	for _, item := range regions {
		if item.GetRegionId() != regionID {
			continue
		}
		gotIDs := make([]string, 0, len(item.GetIndicators()))
		for _, indicator := range item.GetIndicators() {
			gotIDs = append(gotIDs, indicator.GetIndicator())
			assert.Equal(t, "label:"+indicator.GetIndicator(), indicator.GetLabel())
		}
		assert.Equal(t, wantIDs, gotIDs)
		return
	}
	t.Fatalf("region %d was not returned", regionID)
}
