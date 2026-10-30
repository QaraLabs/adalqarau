package home

import (
	"context"
	"sync/atomic"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	homemocks "github.com/QaraLabs/adalqarau/src/backend/internal/service/home/mocks"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

type indicatorAccessStub struct {
	features map[string]bool
	err      error
	calls    atomic.Int32
}

func (s *indicatorAccessStub) AccessibleIndicators(context.Context) (map[string]bool, error) {
	s.calls.Add(1)
	return s.features, s.err
}

func TestGetIndicatorsSummaryPublishesCatalogAndPreservesAssignedRegionScope(t *testing.T) {
	t.Parallel()

	publicIDs := []string{
		indicatormodel.ContractSumIncrease,
		indicatormodel.SuperDumping,
		indicatormodel.MinimalDumping,
		indicatormodel.AcceleratedPayments,
		indicatormodel.AnomalousPrices,
		indicatormodel.ContractFragmentation,
		indicatormodel.PartnershipIntensity,
		indicatormodel.JointBidders,
		indicatormodel.SeasonalYearEndSpike,
		indicatormodel.DuplicatePlanCosts,
		indicatormodel.UnitQuantityAnomalies,
		indicatormodel.DirectAwardConcentration,
		indicatormodel.RepeatedNeed,
		indicatormodel.MultiSupplierFragmentation,
		indicatormodel.PaymentWithoutAct,
		indicatormodel.SharedSupplierContacts,
		indicatormodel.AnomalousPrepayment,
	}
	tests := []struct {
		name            string
		roles           auth.UserRoles
		regions         region.Regions
		features        map[string]bool
		wantIDs         []string
		wantAccessCalls int32
	}{
		{
			name:            "unrestricted admin",
			roles:           auth.UserRoles{auth.UserRoleAdmin},
			regions:         region.Regions{region.Unspecified},
			features:        map[string]bool{},
			wantIDs:         publicIDs,
			wantAccessCalls: 1,
		},
		{
			name:    "unrestricted user",
			roles:   auth.UserRoles{auth.UserRoleUser},
			regions: region.Regions{region.Unspecified},
			wantIDs: publicIDs,
		},
		{
			name:    "scoped user",
			roles:   auth.UserRoles{auth.UserRoleUser},
			regions: region.Regions{region.Astana},
			wantIDs: publicIDs,
		},
		{
			name:            "scoped admin",
			roles:           auth.UserRoles{auth.UserRoleAdmin},
			regions:         region.Regions{region.Astana},
			features:        map[string]bool{},
			wantIDs:         publicIDs,
			wantAccessCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := homemocks.NewRepositoryMock(t)
			repo.GetIndicatorsSummaryMock.Set(
				func(_ context.Context, gotRegions region.Regions, year int32) (
					[]homemodel.IndicatorSummary,
					error,
				) {
					assert.Equal(t, tt.regions, gotRegions)
					assert.Equal(t, int32(2025), year)
					return homeSummaryFixture(), nil
				},
			)
			repo.GetAvailableYearsMock.Set(
				func(context.Context) ([]int32, error) { return []int32{2025}, nil },
			)
			access := &indicatorAccessStub{features: tt.features}
			implementation := NewHomeServiceServer(homesvc.NewService(repo, nil, nil), access)
			ctx := context_info.SetContextInfo(context.Background(), context_info.ContextInfo{
				UserID: 1, Username: "home-test", Roles: tt.roles, Regions: tt.regions,
			})
			year := int32(2025)

			response, err := implementation.GetIndicatorsSummary(
				ctx,
				connect.NewRequest(&pb.GetIndicatorsSummaryRequest{Year: &year}),
			)
			require.NoError(t, err)

			gotIDs := make([]string, 0, len(response.Msg.GetIndicators()))
			for _, summary := range response.Msg.GetIndicators() {
				gotIDs = append(gotIDs, summary.GetIndicator())
				assert.Equal(t, int64(10), summary.GetTotal())
			}
			assert.Equal(t, tt.wantIDs, gotIDs)
			assert.Equal(t, tt.wantAccessCalls, access.calls.Load())
		})
	}
}

func TestGetIndicatorsSummaryFailsClosedBeforeRepository(t *testing.T) {
	t.Parallel()

	year := int32(2025)
	t.Run("missing authenticated context", func(t *testing.T) {
		repo := homemocks.NewRepositoryMock(t)
		implementation := NewHomeServiceServer(homesvc.NewService(repo, nil, nil), nil)

		_, err := implementation.GetIndicatorsSummary(
			context.Background(),
			connect.NewRequest(&pb.GetIndicatorsSummaryRequest{Year: &year}),
		)

		require.Error(t, err)
	})

}

func homeSummaryFixture() []homemodel.IndicatorSummary {
	ids := []string{
		indicatormodel.ContractSumIncrease,
		indicatormodel.SuperDumping,
		indicatormodel.MinimalDumping,
		indicatormodel.AcceleratedPayments,
		indicatormodel.AnomalousPrices,
		indicatormodel.ContractFragmentation,
		indicatormodel.PartnershipIntensity,
		indicatormodel.JointBidders,
		indicatormodel.SeasonalYearEndSpike,
		indicatormodel.DuplicatePlanCosts,
		indicatormodel.UnitQuantityAnomalies,
		indicatormodel.DirectAwardConcentration,
		indicatormodel.RepeatedNeed,
		indicatormodel.MultiSupplierFragmentation,
		indicatormodel.PaymentWithoutAct,
		indicatormodel.SharedSupplierContacts,
		indicatormodel.AnomalousPrepayment,
		"FUTURE_UNCLASSIFIED_INDICATOR",
	}
	result := make([]homemodel.IndicatorSummary, 0, len(ids))
	for _, id := range ids {
		result = append(result, homemodel.IndicatorSummary{
			Indicator: id,
			Label:     id,
			Total:     10,
		})
	}
	return result
}
