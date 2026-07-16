package home

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	homemocks "github.com/QaraLabs/adalqarau/src/backend/internal/service/home/mocks"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func TestHomeActivityFeedsPassExactRoleFlagAndRegionScope(t *testing.T) {
	t.Parallel()

	publicIDs := []int32{1, 5, 6, 3, 8, 9, 2, 7}
	allIDs := append(append([]int32(nil), publicIDs...), 11, 12, 13)
	tests := []struct {
		name       string
		roles      auth.UserRoles
		regions    region.Regions
		features   map[string]bool
		wantIDs    []int32
		wantChecks int32
	}{
		{
			name: "non-admin ignores supplied flags", roles: auth.UserRoles{auth.UserRoleUser},
			regions: region.Regions{region.Astana}, features: allHomeProtectedFeatures(),
			wantIDs: publicIDs,
		},
		{
			name: "unrestricted admin with all flags", roles: auth.UserRoles{auth.UserRoleAdmin},
			regions: region.Regions{region.Unspecified}, features: allHomeProtectedFeatures(),
			wantIDs: allIDs, wantChecks: 2,
		},
		{
			name: "scoped admin with one flag", roles: auth.UserRoles{auth.UserRoleAdmin},
			regions:  region.Regions{region.Astana},
			features: map[string]bool{"seasonal_year_end_spike": true},
			wantIDs:  append(append([]int32(nil), publicIDs...), 11), wantChecks: 2,
		},
		{
			name: "admin without flags", roles: auth.UserRoles{auth.UserRoleAdmin},
			regions: region.Regions{region.Unspecified}, features: map[string]bool{},
			wantIDs: publicIDs, wantChecks: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := homemocks.NewRepositoryMock(t)
			repo.GetMyActivityMock.Set(func(
				_ context.Context,
				username string,
				regions region.Regions,
				indicatorIDs []int32,
				limit int32,
			) ([]homerepo.ActivityItem, error) {
				assert.Equal(t, "analyst", username)
				assert.Equal(t, tt.regions, regions)
				assert.Equal(t, tt.wantIDs, indicatorIDs)
				assert.Equal(t, int32(20), limit)
				return []homerepo.ActivityItem{{
					ID: 1, Timestamp: time.Unix(1, 0), Action: "resolved",
					Indicator: "JOINT_BIDDERS", IndicatorLabel: "Совместные участия в тендерах",
					EntityID: 77, Username: username, RegionID: int32(region.Astana),
				}}, nil
			})
			repo.GetRecentDecisionsMock.Set(func(
				_ context.Context,
				regions region.Regions,
				indicatorIDs []int32,
				limit int32,
			) ([]homerepo.DecisionItem, error) {
				assert.Equal(t, tt.regions, regions)
				assert.Equal(t, tt.wantIDs, indicatorIDs)
				assert.Equal(t, int32(10), limit)
				return []homerepo.DecisionItem{{
					Indicator: "ANOMALOUS_PRICES", IndicatorLabel: "Аномальные цены",
					EntityID: 88, Status: "RESOLVED", ResolvedBy: "admin",
					ResolvedAt: time.Unix(2, 0), RegionID: int32(region.Astana),
				}}, nil
			})
			access := &indicatorAccessStub{features: tt.features}
			implementation := NewHomeServiceServer(homesvc.NewService(repo, nil), access)
			ctx := context_info.SetContextInfo(context.Background(), context_info.ContextInfo{
				UserID: 1, Username: "analyst", Roles: tt.roles, Regions: tt.regions,
			})

			activity, err := implementation.GetMyActivity(
				ctx, connect.NewRequest(&pb.GetMyActivityRequest{Limit: 20}),
			)
			require.NoError(t, err)
			require.Len(t, activity.Msg.GetItems(), 1)
			assert.Equal(t, "JOINT_BIDDERS", activity.Msg.GetItems()[0].GetIndicator())
			assert.Equal(
				t, "Совместные участия в тендерах #77", activity.Msg.GetItems()[0].GetEntityLabel(),
			)

			decisions, err := implementation.GetRecentDecisions(
				ctx, connect.NewRequest(&pb.GetRecentDecisionsRequest{Limit: 10}),
			)
			require.NoError(t, err)
			require.Len(t, decisions.Msg.GetItems(), 1)
			assert.Equal(t, "ANOMALOUS_PRICES", decisions.Msg.GetItems()[0].GetIndicator())
			assert.Equal(t, "Аномальные цены", decisions.Msg.GetItems()[0].GetIndicatorLabel())
			assert.Equal(t, tt.wantChecks, access.calls.Load())
		})
	}
}

func TestTeamActivityPassesExactAdminScope(t *testing.T) {
	t.Parallel()

	wantIDs := []int32{1, 5, 6, 3, 8, 9, 2, 7, 11, 12, 13}
	repo := homemocks.NewRepositoryMock(t)
	repo.GetTeamActivityMock.Set(func(
		_ context.Context,
		username *string,
		regions region.Regions,
		indicatorIDs []int32,
		limit int32,
	) ([]homerepo.ActivityItem, error) {
		require.NotNil(t, username)
		assert.Equal(t, "selected", *username)
		assert.Equal(t, region.Regions{region.Astana}, regions)
		assert.Equal(t, wantIDs, indicatorIDs)
		assert.Equal(t, int32(50), limit)
		return nil, nil
	})
	access := &indicatorAccessStub{features: allHomeProtectedFeatures()}
	implementation := NewHomeServiceServer(homesvc.NewService(repo, nil), access)
	ctx := context_info.SetContextInfo(context.Background(), context_info.ContextInfo{
		UserID: 1, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin},
		Regions: region.Regions{region.Astana},
	})
	selected := "selected"

	_, err := implementation.GetTeamActivity(ctx, connect.NewRequest(&pb.GetTeamActivityRequest{
		Username: &selected, Limit: 50,
	}))
	require.NoError(t, err)
	assert.Equal(t, int32(1), access.calls.Load())
}

func TestHomeActivityFeedsFailClosedBeforeRepository(t *testing.T) {
	t.Parallel()

	t.Run("feature access revoked or unavailable", func(t *testing.T) {
		repo := homemocks.NewRepositoryMock(t)
		access := &indicatorAccessStub{err: errors.New("access unavailable")}
		implementation := NewHomeServiceServer(homesvc.NewService(repo, nil), access)
		ctx := context_info.SetContextInfo(context.Background(), context_info.ContextInfo{
			UserID: 1, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin},
			Regions: region.Regions{region.Astana},
		})

		_, err := implementation.GetMyActivity(
			ctx, connect.NewRequest(&pb.GetMyActivityRequest{}),
		)
		require.Error(t, err)
		_, err = implementation.GetRecentDecisions(
			ctx, connect.NewRequest(&pb.GetRecentDecisionsRequest{}),
		)
		require.Error(t, err)
		_, err = implementation.GetTeamActivity(
			ctx, connect.NewRequest(&pb.GetTeamActivityRequest{}),
		)
		require.Error(t, err)
		assert.Equal(t, int32(3), access.calls.Load())
	})

	t.Run("missing authenticated region context", func(t *testing.T) {
		repo := homemocks.NewRepositoryMock(t)
		implementation := NewHomeServiceServer(homesvc.NewService(repo, nil), nil)

		_, err := implementation.GetMyActivity(
			context.Background(), connect.NewRequest(&pb.GetMyActivityRequest{}),
		)
		require.Error(t, err)
	})
}
