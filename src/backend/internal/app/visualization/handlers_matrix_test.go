package visualization

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
)

var _visualizationIndicatorIDs = []string{
	"CONTRACT_SUM_INCREASE",
	"SUPER_DUMPING",
	"MINIMAL_DUMPING",
	"ACCELERATED_PAYMENTS",
	"ANOMALOUS_PRICES",
	"CONTRACT_FRAGMENTATION",
	"PARTNERSHIP_INTENSITY",
	"JOINT_BIDDERS",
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

var visualizationUpdatedAt = time.Date(2026, time.July, 24, 12, 0, 0, 0, time.UTC)

// visualizationRepository serves the fixtures behind the three visualization
// endpoints. Repository stays nil so that any other call fails the test.
type visualizationRepository struct {
	homesvc.Repository
	protectedYearChecks atomic.Int32
}

func (r *visualizationRepository) GetIndicatorsByYear(context.Context, int32, int32) ([]homemodel.IndicatorYearData, error) {
	result := make([]homemodel.IndicatorYearData, 0, len(_visualizationIndicatorIDs)+1)
	for _, item := range fixtureIndicatorYears() {
		if item.Indicator == "FUTURE_UNCLASSIFIED_INDICATOR" {
			result = append(result, item)
			continue
		}
		if slices.Contains(_visualizationIndicatorIDs, item.Indicator) {
			result = append(result, item)
		}
	}
	return result, nil
}

func (r *visualizationRepository) GetIndicatorsByRegion(context.Context, int32, []homemodel.RegionName) ([]homemodel.RegionIndicatorData, error) {
	return fixtureRegionIndicators(), nil
}

func (r *visualizationRepository) GetIndicatorsByYearAndRegion(_ context.Context, regionID, _, _ int32) (*homemodel.RegionalTrendsResult, error) {
	return &homemodel.RegionalTrendsResult{
		RegionID: regionID, RegionName: region.NameByID(regionID),
		Indicators: fixtureIndicatorYears(),
	}, nil
}

func (r *visualizationRepository) GetAnalyticsLastUpdatedAt(context.Context) (*time.Time, error) {
	updatedAt := visualizationUpdatedAt
	return &updatedAt, nil
}

// noRegionNames makes the service fall back to its built-in region list.
type noRegionNames struct {
	homesvc.NameRepository
}

func (noRegionNames) ListRegions(context.Context) ([]homemodel.RegionName, error) {
	return nil, nil
}

func (r *visualizationRepository) GetProtectedIndicatorsByYear(
	_ context.Context,
	fromYear, toYear int32,
	allowedIndicatorIDs []string,
) ([]homemodel.IndicatorYearData, error) {
	r.protectedYearChecks.Add(1)
	allowed := make(map[string]bool, len(allowedIndicatorIDs))
	for _, indicatorID := range allowedIndicatorIDs {
		allowed[indicatorID] = true
	}
	result := make([]homemodel.IndicatorYearData, 0, len(allowed))
	for _, item := range fixtureIndicatorYears() {
		if allowed[item.Indicator] && item.Years[0].Year >= fromYear && item.Years[0].Year <= toYear {
			result = append(result, item)
		}
	}
	return result, nil
}

func TestVisualizationHandlersExposePublicCatalogAcrossRolesAndRegions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                    string
		roles                   auth.UserRoles
		regions                 region.Regions
		wantNational            []string
		wantAstana              []string
		wantAlmaty              []string
		wantAccessChecks        int32
		wantProtectedYearChecks int32
	}{
		{
			name:             "unrestricted admin",
			roles:            auth.UserRoles{auth.UserRoleAdmin},
			regions:          region.Regions{region.Unspecified},
			wantNational:     _visualizationIndicatorIDs,
			wantAstana:       _visualizationIndicatorIDs,
			wantAlmaty:       _visualizationIndicatorIDs,
			wantAccessChecks: 4,
		},
		{
			name:             "explicit full region list grants national access",
			roles:            auth.UserRoles{auth.UserRoleAdmin},
			regions:          region.AllConcreteRegions(),
			wantNational:     _visualizationIndicatorIDs,
			wantAstana:       _visualizationIndicatorIDs,
			wantAlmaty:       _visualizationIndicatorIDs,
			wantAccessChecks: 4,
		},
		{
			name:             "unrestricted admin ignores obsolete flags",
			roles:            auth.UserRoles{auth.UserRoleAdmin},
			regions:          region.Regions{region.Unspecified},
			wantNational:     _visualizationIndicatorIDs,
			wantAstana:       _visualizationIndicatorIDs,
			wantAlmaty:       _visualizationIndicatorIDs,
			wantAccessChecks: 4,
		},
		{
			name:         "non-admin ignores supplied flags",
			roles:        auth.UserRoles{auth.UserRoleUser},
			regions:      region.Regions{region.Unspecified},
			wantNational: _visualizationIndicatorIDs,
			wantAstana:   _visualizationIndicatorIDs,
			wantAlmaty:   _visualizationIndicatorIDs,
		},
		{
			name:             "public indicators ignore admin region scope",
			roles:            auth.UserRoles{auth.UserRoleAdmin},
			regions:          region.Regions{region.Astana},
			wantNational:     _visualizationIndicatorIDs,
			wantAstana:       _visualizationIndicatorIDs,
			wantAlmaty:       _visualizationIndicatorIDs,
			wantAccessChecks: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := authctx.SetContextInfo(context.Background(), authctx.ContextInfo{
				UserID: 1, Username: "visualization-test", Roles: tt.roles, Regions: tt.regions,
			})
			slices := runVisualizationSlices(t, ctx)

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

	slices := runVisualizationSlices(t, context.Background())

	assertIndicatorYears(t, slices.byYear.GetIndicators(), _visualizationIndicatorIDs)
	assertRegionIndicators(
		t,
		slices.byRegion.GetRegions(),
		int32(region.Astana),
		_visualizationIndicatorIDs,
	)
	assertIndicatorYears(t, slices.astanaTrend.GetIndicators(), _visualizationIndicatorIDs)
	assert.Zero(t, slices.accessChecks)
}

func TestVisualizationHandlersFailClosedBeforeRepositoryWhenAccessLookupFails(t *testing.T) {
	t.Parallel()

	// A nil repository panics on any call, so this also proves none was made.
	access := &visualizationAccessStub{err: errors.New("access unavailable")}
	implementation := NewVisualizationServiceServer(slog.New(slog.DiscardHandler), homesvc.NewService(nil, nil, nil), access)
	ctx := authctx.SetContextInfo(context.Background(), authctx.ContextInfo{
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
) visualizationSlices {
	t.Helper()

	repo := &visualizationRepository{}

	access := &visualizationAccessStub{}
	implementation := NewVisualizationServiceServer(slog.New(slog.DiscardHandler), homesvc.NewService(repo, noRegionNames{}, nil), access)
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

	for _, lastUpdated := range []*timestamppb.Timestamp{
		byYear.Msg.GetLastUpdated(), byRegion.Msg.GetLastUpdated(),
		astanaTrend.Msg.GetLastUpdated(), almatyTrend.Msg.GetLastUpdated(),
	} {
		require.NotNil(t, lastUpdated)
		assert.Equal(t, visualizationUpdatedAt, lastUpdated.AsTime())
	}

	return visualizationSlices{
		byYear: byYear.Msg, byRegion: byRegion.Msg,
		astanaTrend: astanaTrend.Msg, almatyTrend: almatyTrend.Msg,
		accessChecks: access.calls.Load(), protectedYearChecks: repo.protectedYearChecks.Load(),
	}
}

func fixtureIndicatorSummaries() []homemodel.IndicatorSummary {
	ids := append([]string(nil), _visualizationIndicatorIDs...)
	ids = append(ids, "FUTURE_UNCLASSIFIED_INDICATOR")
	result := make([]homemodel.IndicatorSummary, 0, len(ids))
	for index, id := range ids {
		value := int64(index + 1)
		if id == "FUTURE_UNCLASSIFIED_INDICATOR" {
			value = 10_000
		}
		result = append(result, homemodel.IndicatorSummary{
			Indicator: id,
			Label:     "label:" + id,
			Total:     value,
		})
	}
	return result
}

func fixtureIndicatorYears() []homemodel.IndicatorYearData {
	result := make([]homemodel.IndicatorYearData, 0, len(fixtureIndicatorSummaries()))
	for index, summary := range fixtureIndicatorSummaries() {
		result = append(result, homemodel.IndicatorYearData{
			Indicator: summary.Indicator,
			Label:     summary.Label,
			Years: []homemodel.YearCount{
				{Year: 2025, Count: int64(index + 1)},
			},
		})
	}
	return result
}

func fixtureRegionIndicators() []homemodel.RegionIndicatorData {
	regionIDs := []region.Region{region.Astana, region.Almaty}
	result := make([]homemodel.RegionIndicatorData, 0, len(regionIDs))
	for _, regionID := range regionIDs {
		indicators := make([]homemodel.IndicatorCount, 0, len(fixtureIndicatorSummaries()))
		for index, summary := range fixtureIndicatorSummaries() {
			indicators = append(indicators, homemodel.IndicatorCount{
				Indicator: summary.Indicator, Label: summary.Label, Count: int64(index + 1),
			})
		}
		result = append(result, homemodel.RegionIndicatorData{
			RegionID: int32(regionID), RegionName: regionID.String(), Indicators: indicators,
		})
	}
	return result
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
