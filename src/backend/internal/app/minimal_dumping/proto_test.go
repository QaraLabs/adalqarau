package minimaldumping

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMinimalDumpingContractMappings(t *testing.T) {
	t.Parallel()

	contract := analysis.MinimalDumpingContract{DumpingContractBase: analysis.DumpingContractBase{
		ID: 456, DumpingPercentage: 20.5, TotalPlannedSum: 200000.75,
		TotalContractSum: 180000.5, FaktTradeName: "method", RegionID: 8, Year: 2025,
		Customer: company.Company{PID: 3, BIN: "C"},
		Supplier: company.Company{PID: 4, BIN: "S"},
	}}

	got := toProtoMinimalDumpingContract(contract)
	assert.Equal(t, contract.ID, got.GetId())
	assert.InDelta(t, contract.DumpingPercentage, got.GetDumpingPercentage(), 0.001)
	assert.InDelta(t, contract.TotalPlannedSum, got.GetTotalPlannedSum(), 0.001)
	assert.InDelta(t, contract.TotalContractSum, got.GetTotalContractSum(), 0.001)
	assert.Equal(t, contract.FaktTradeName, got.GetFaktTradeMethod())
	assert.Equal(t, contract.Customer.BIN, got.GetCustomer().GetBin())
	assert.Equal(t, contract.Supplier.BIN, got.GetSupplier().GetBin())
	assert.Equal(t, int32(contract.RegionID), got.GetRegionId())
	assert.Equal(t, int32(contract.Year), got.GetYear())

	require.Len(t, toProtoMinimalDumpingContracts([]analysis.MinimalDumpingContract{contract}), 1)
	assert.Nil(t, toProtoMinimalDumpingContracts(nil))
}
