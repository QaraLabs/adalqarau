package partnershipintensity

import (
	"testing"

	"github.com/stretchr/testify/require"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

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
