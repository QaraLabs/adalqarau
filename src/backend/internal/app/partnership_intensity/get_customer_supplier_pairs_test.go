package partnershipintensity

import (
	"context"
	"log/slog"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

type filterOptionsRepository struct {
	indicator.PartnershipIntensityRepository
	years []int32
}

func (r filterOptionsRepository) AvailableYears(context.Context) ([]int32, error) {
	return r.years, nil
}

func TestGetFilterOptionsReturnsAvailableYears(t *testing.T) {
	repository := filterOptionsRepository{years: []int32{2026, 2025}}
	implementation := NewCustomerSupplierPairServiceServer(
		slog.New(slog.DiscardHandler),
		indicator.NewPartnershipIntensity(repository, nil, nil),
	)
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 1, Username: "test", Regions: region.Regions{region.Astana},
	})

	response, err := implementation.GetFilterOptions(
		ctx,
		connect.NewRequest(&pb.PartnershipIntensityServiceGetFilterOptionsRequest{}),
	)

	require.NoError(t, err)
	require.Equal(t, []int32{2026, 2025}, response.Msg.GetOptions().GetYears())
}

func TestValidatePartnershipFilters(t *testing.T) {
	tests := []struct {
		name    string
		filters *pbshared.CommonFilters
		wantErr bool
	}{
		{name: "empty"},
		{name: "supported annual filters", filters: &pbshared.CommonFilters{
			Years: []int32{2026}, Regions: []pbshared.Region{pbshared.Region_REGION_ASTANA},
			Search: &pbshared.SearchFilter{CustomerBin: "123", Supplier: "supplier", Id: "42"},
		}},
		{name: "month", filters: &pbshared.CommonFilters{Months: []int32{1}}, wantErr: true},
		{name: "trade method", filters: &pbshared.CommonFilters{TradeMethods: []string{"auction"}}, wantErr: true},
		{name: "contract", filters: &pbshared.CommonFilters{Search: &pbshared.SearchFilter{ContractId: "42"}}, wantErr: true},
		{name: "tender", filters: &pbshared.CommonFilters{Search: &pbshared.SearchFilter{TenderId: "42"}}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePartnershipFilters(test.filters)
			if test.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}
