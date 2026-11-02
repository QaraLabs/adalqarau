package home

import (
	"context"
	"sync/atomic"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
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

// summaryRepository serves the home summary and records the scope it was asked
// for. Repository stays nil so that any other call fails the test.
type summaryRepository struct {
	homesvc.Repository
	regions region.Regions
	year    int32
}

func (r *summaryRepository) GetIndicatorsSummary(_ context.Context, regions region.Regions, year int32) ([]homemodel.IndicatorSummary, error) {
	r.regions, r.year = regions, year
	return homeSummaryFixture(), nil
}

func (r *summaryRepository) GetAvailableYears(context.Context) ([]int32, error) {
	return []int32{2025}, nil
}

func TestGetIndicatorsSummaryPublishesCatalogAndPreservesAssignedRegionScope(t *testing.T) {
	t.Parallel()

	publicIDs := []string{
		indicator.ContractSumIncrease,
		indicator.SuperDumping,
		indicator.MinimalDumping,
		indicator.AcceleratedPayments,
		indicator.AnomalousPrices,
		indicator.ContractFragmentation,
		indicator.PartnershipIntensity,
		indicator.JointBidders,
		indicator.SeasonalYearEndSpike,
		indicator.DuplicatePlanCosts,
		indicator.UnitQuantityAnomalies,
		indicator.DirectAwardConcentration,
		indicator.RepeatedNeed,
		indicator.MultiSupplierFragmentation,
		indicator.PaymentWithoutAct,
		indicator.SharedSupplierContacts,
		indicator.AnomalousPrepayment,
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
			repo := &summaryRepository{}
			access := &indicatorAccessStub{features: tt.features}
			implementation := NewHomeServiceServer(homesvc.NewService(repo, nil, nil), access)
			ctx := authctx.SetContextInfo(context.Background(), authctx.ContextInfo{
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
			assert.Equal(t, tt.regions, repo.regions)
			assert.Equal(t, year, repo.year)
			assert.Equal(t, []int32{2025}, response.Msg.GetAvailableYears())
		})
	}
}

func TestGetIndicatorsSummaryFailsClosedBeforeRepository(t *testing.T) {
	t.Parallel()

	year := int32(2025)
	t.Run("missing authenticated context", func(t *testing.T) {
		// A nil repository panics on any call, so this also proves none was made.
		implementation := NewHomeServiceServer(homesvc.NewService(nil, nil, nil), nil)

		_, err := implementation.GetIndicatorsSummary(
			context.Background(),
			connect.NewRequest(&pb.GetIndicatorsSummaryRequest{Year: &year}),
		)

		require.Error(t, err)
	})

}

func homeSummaryFixture() []homemodel.IndicatorSummary {
	ids := []string{
		indicator.ContractSumIncrease,
		indicator.SuperDumping,
		indicator.MinimalDumping,
		indicator.AcceleratedPayments,
		indicator.AnomalousPrices,
		indicator.ContractFragmentation,
		indicator.PartnershipIntensity,
		indicator.JointBidders,
		indicator.SeasonalYearEndSpike,
		indicator.DuplicatePlanCosts,
		indicator.UnitQuantityAnomalies,
		indicator.DirectAwardConcentration,
		indicator.RepeatedNeed,
		indicator.MultiSupplierFragmentation,
		indicator.PaymentWithoutAct,
		indicator.SharedSupplierContacts,
		indicator.AnomalousPrepayment,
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
