package riskindicators

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/risk_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func TestRemovedPrePaymentSumMultiplierRPCsReturnNotFound(t *testing.T) {
	t.Parallel()

	implementation := NewRiskIndicatorsServiceServer(nil)
	tests := []struct {
		name string
		call func() error
	}{
		{"list", func() error {
			_, err := implementation.ListPrePaymentSumMultipliers(
				t.Context(),
				connect.NewRequest(&pb.ListPrePaymentSumMultipliersRequest{}),
			)
			return err
		}},
		{"years", func() error {
			_, err := implementation.ListPrePaymentSumMultiplierYears(
				t.Context(),
				connect.NewRequest(&pb.ListPrePaymentSumMultiplierYearsRequest{}),
			)
			return err
		}},
		{"process", func() error {
			_, err := implementation.ProcessPrePaymentSumMultipliers(
				t.Context(),
				connect.NewRequest(&pb.ProcessPrePaymentSumMultipliersRequest{}),
			)
			return err
		}},
		{"update", func() error {
			_, err := implementation.UpdatePrePaymentSumMultiplier(
				t.Context(),
				connect.NewRequest(&pb.UpdatePrePaymentSumMultiplierRequest{}),
			)
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			require.Error(t, err)
			assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
		})
	}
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
			)

			require.NoError(t, err)
			assert.Equal(t, tt.want, filter.RegionIDs)
		})
	}
}
