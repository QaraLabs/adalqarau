package partnershipintensity

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomerSupplierPairMappings(t *testing.T) {
	t.Parallel()

	pair := analysis.CustomerSupplierPair{
		ID: 123, Count: 15, CustomerPercentage: 75.5, SupplierPercentage: 80.2,
		Customer: company.Company{PID: 1, BIN: "C"},
		Supplier: company.Company{PID: 2, BIN: "S"},
		Year:     2026, RegionID: 9,
	}

	got := toProtoCustomerSupplierPair(pair)
	assert.Equal(t, pair.ID, got.GetId())
	assert.Equal(t, int32(pair.Count), got.GetCount())
	assert.InDelta(t, pair.CustomerPercentage, got.GetCustomerPercentage(), 0.001)
	assert.InDelta(t, pair.SupplierPercentage, got.GetSupplierPercentage(), 0.001)
	assert.Equal(t, pair.Customer.BIN, got.GetCustomer().GetBin())
	assert.Equal(t, pair.Supplier.BIN, got.GetSupplier().GetBin())
	assert.Equal(t, pair.Year, got.GetYear())
	assert.Equal(t, pair.RegionID, got.GetRegionId())

	require.Len(t, toProtoCustomerSupplierPairs([]analysis.CustomerSupplierPair{pair}), 1)
	assert.Nil(t, toProtoCustomerSupplierPairs(nil))
}
