package home

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	homemocks "github.com/QaraLabs/adalqarau/src/backend/internal/service/home/mocks"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func publicTaskIndicatorIDs() []string {
	return []string{
		indicatormodel.ContractSumIncrease,
		indicatormodel.SuperDumping,
		indicatormodel.MinimalDumping,
		indicatormodel.AcceleratedPayments,
		indicatormodel.AnomalousPrices,
		indicatormodel.ContractFragmentation,
		indicatormodel.PartnershipIntensity,
		indicatormodel.JointBidders,
	}
}

func TestGetMyTasksReturnsAuthorizedTotalBeyondLimitForRoleFlagAndRegionScope(t *testing.T) {
	t.Parallel()

	publicIDs := publicTaskIndicatorIDs()
	allIDs := append(
		append([]string(nil), publicIDs...),
		indicatormodel.SeasonalYearEndSpike,
		indicatormodel.DuplicatePlanCosts,
		indicatormodel.UnitQuantityAnomalies,
	)
	tests := []struct {
		name            string
		roles           auth.UserRoles
		regions         region.Regions
		features        map[string]bool
		wantIDs         []string
		wantPageIDs     []string
		wantTotal       int64
		wantAccessCalls int32
	}{
		{
			name: "non-admin receives public tasks only", roles: auth.UserRoles{auth.UserRoleUser},
			regions: region.Regions{region.Astana}, features: allHomeProtectedFeatures(),
			wantIDs: publicIDs, wantPageIDs: publicIDs[:2], wantTotal: 14,
		},
		{
			name: "admin without flags receives public tasks only", roles: auth.UserRoles{auth.UserRoleAdmin},
			regions: region.Regions{region.Unspecified}, features: map[string]bool{},
			wantIDs: publicIDs, wantPageIDs: publicIDs[:2], wantTotal: 17, wantAccessCalls: 1,
		},
		{
			name:  "all-region admin receives every enabled protected task",
			roles: auth.UserRoles{auth.UserRoleAdmin}, regions: region.Regions{region.Unspecified},
			features: allHomeProtectedFeatures(), wantIDs: allIDs,
			wantPageIDs: []string{
				indicatormodel.SeasonalYearEndSpike,
				indicatormodel.UnitQuantityAnomalies,
			},
			wantTotal: 29, wantAccessCalls: 1,
		},
		{
			name: "scoped admin receives exactly enabled protected tasks", roles: auth.UserRoles{auth.UserRoleAdmin},
			regions: region.Regions{region.Astana},
			features: map[string]bool{
				indicatormodel.FeatureSeasonalYearEndSpike: true,
				indicatormodel.FeatureDuplicatePlanCosts:   true,
			},
			wantIDs: append(
				append([]string(nil), publicIDs...),
				indicatormodel.SeasonalYearEndSpike,
				indicatormodel.DuplicatePlanCosts,
			),
			wantPageIDs: []string{
				indicatormodel.SeasonalYearEndSpike,
				indicatormodel.DuplicatePlanCosts,
			},
			wantTotal:       23,
			wantAccessCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := homemocks.NewRepositoryMock(t)
			repo.GetMyTasksMock.Set(func(
				_ context.Context,
				username string,
				regions region.Regions,
				allowedIndicatorIDs []string,
				limit int32,
			) ([]homerepo.MyTask, int64, error) {
				assert.Equal(t, "analyst", username)
				assert.Equal(t, tt.regions, regions)
				assert.Equal(t, tt.wantIDs, allowedIndicatorIDs)
				assert.Equal(t, int32(2), limit)
				tasks := make([]homerepo.MyTask, 0, len(tt.wantPageIDs))
				for index, indicatorID := range tt.wantPageIDs {
					tasks = append(tasks, homerepo.MyTask{
						Indicator: indicatorID, EntityID: int64(index + 1),
						RegionID: int32(region.Astana),
					})
				}
				return tasks, tt.wantTotal, nil
			})
			access := &indicatorAccessStub{features: tt.features}
			implementation := NewHomeServiceServer(homesvc.NewService(repo, nil), access)
			ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
				UserID: 1, Username: "analyst", Roles: tt.roles, Regions: tt.regions,
			})

			response, err := implementation.GetMyTasks(
				ctx, connect.NewRequest(&pb.GetMyTasksRequest{Limit: 2}),
			)
			require.NoError(t, err)
			gotIDs := make([]string, 0, len(response.Msg.GetTasks()))
			for _, task := range response.Msg.GetTasks() {
				gotIDs = append(gotIDs, task.GetIndicator())
			}
			assert.Equal(t, tt.wantPageIDs, gotIDs)
			assert.Equal(t, tt.wantTotal, response.Msg.GetTotal())
			assert.Greater(t, response.Msg.GetTotal(), int64(len(response.Msg.GetTasks())))
			assert.Equal(t, tt.wantAccessCalls, access.calls.Load())
		})
	}
}

func TestGetAllTasksIntersectsRequestedAndAssignedRegions(t *testing.T) {
	t.Parallel()

	allIDs := append(
		append([]string(nil), publicTaskIndicatorIDs()...),
		indicatormodel.SeasonalYearEndSpike,
		indicatormodel.DuplicatePlanCosts,
		indicatormodel.UnitQuantityAnomalies,
	)
	tests := []struct {
		name       string
		assigned   region.Regions
		requested  []int32
		wantRegion region.Regions
	}{
		{
			name:     "unrestricted admin may request one region",
			assigned: region.Regions{region.Unspecified}, requested: []int32{int32(region.Almaty)},
			wantRegion: region.Regions{region.Almaty},
		},
		{
			name:     "unrestricted admin may request all regions",
			assigned: region.Regions{region.Unspecified}, requested: []int32{int32(region.Unspecified)},
			wantRegion: region.Regions{},
		},
		{
			name:     "scoped admin defaults to assigned scope",
			assigned: region.Regions{region.Astana}, wantRegion: region.Regions{region.Astana},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := homemocks.NewRepositoryMock(t)
			repo.GetAllTasksMock.Set(func(
				_ context.Context,
				regions region.Regions,
				allowedIndicatorIDs []string,
				assignedTo *string,
				limit int32,
			) ([]homerepo.MyTask, int64, error) {
				assert.Equal(t, tt.wantRegion, regions)
				assert.Equal(t, allIDs, allowedIndicatorIDs)
				assert.Nil(t, assignedTo)
				assert.Equal(t, int32(50), limit)
				return nil, int64(len(allIDs)), nil
			})
			access := &indicatorAccessStub{features: allHomeProtectedFeatures()}
			implementation := NewHomeServiceServer(homesvc.NewService(repo, nil), access)
			ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
				UserID: 1, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin},
				Regions: tt.assigned,
			})

			response, err := implementation.GetAllTasks(ctx, connect.NewRequest(&pb.GetAllTasksRequest{
				RegionIds: tt.requested, Limit: 50,
			}))
			require.NoError(t, err)
			assert.Equal(t, int64(len(allIDs)), response.Msg.GetTotal())
			assert.Equal(t, int32(1), access.calls.Load())
		})
	}
}

func TestTaskHandlersFailClosedBeforeRepository(t *testing.T) {
	t.Parallel()

	t.Run("admin feature access error", func(t *testing.T) {
		repo := homemocks.NewRepositoryMock(t)
		implementation := NewHomeServiceServer(
			homesvc.NewService(repo, nil),
			&indicatorAccessStub{err: errors.New("access unavailable")},
		)
		ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
			UserID: 1, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin},
			Regions: region.Regions{region.Astana},
		})

		_, err := implementation.GetMyTasks(ctx, connect.NewRequest(&pb.GetMyTasksRequest{}))
		require.Error(t, err)
		_, err = implementation.GetAllTasks(ctx, connect.NewRequest(&pb.GetAllTasksRequest{}))
		require.Error(t, err)
	})

	t.Run("scoped admin cannot escape assigned region", func(t *testing.T) {
		repo := homemocks.NewRepositoryMock(t)
		implementation := NewHomeServiceServer(
			homesvc.NewService(repo, nil),
			&indicatorAccessStub{features: allHomeProtectedFeatures()},
		)
		ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
			UserID: 1, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin},
			Regions: region.Regions{region.Astana},
		})

		_, err := implementation.GetAllTasks(ctx, connect.NewRequest(&pb.GetAllTasksRequest{
			RegionIds: []int32{int32(region.Almaty)},
		}))
		require.Error(t, err)
	})

	t.Run("non-admin cannot list team tasks", func(t *testing.T) {
		repo := homemocks.NewRepositoryMock(t)
		implementation := NewHomeServiceServer(homesvc.NewService(repo, nil), nil)
		ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
			UserID: 1, Username: "user", Roles: auth.UserRoles{auth.UserRoleUser},
			Regions: region.Regions{region.Astana},
		})

		_, err := implementation.GetAllTasks(ctx, connect.NewRequest(&pb.GetAllTasksRequest{}))
		require.Error(t, err)
	})

	t.Run("missing authenticated context", func(t *testing.T) {
		repo := homemocks.NewRepositoryMock(t)
		implementation := NewHomeServiceServer(homesvc.NewService(repo, nil), nil)

		_, err := implementation.GetMyTasks(
			context.Background(), connect.NewRequest(&pb.GetMyTasksRequest{}),
		)
		require.Error(t, err)
	})
}
