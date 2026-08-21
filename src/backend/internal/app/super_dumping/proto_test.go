package superdumping

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDumpingContractMappings(t *testing.T) {
	t.Parallel()

	contract := analysis.DumpingContract{DumpingContractBase: analysis.DumpingContractBase{
		ID: 123, DumpingPercentage: 15.5, TotalPlannedSum: 100000.5,
		TotalContractSum: 95000.25, FaktTradeName: "method", RegionID: 7, Year: 2024,
		Customer: company.Company{PID: 1, BIN: "C"},
		Supplier: company.Company{PID: 2, BIN: "S"},
	}}

	got := toProtoDumpingContract(contract)
	assert.Equal(t, contract.ID, got.GetId())
	assert.InDelta(t, contract.DumpingPercentage, got.GetDumpingPercentage(), 0.001)
	assert.InDelta(t, contract.TotalPlannedSum, got.GetTotalPlannedSum(), 0.001)
	assert.InDelta(t, contract.TotalContractSum, got.GetTotalContractSum(), 0.001)
	assert.Equal(t, contract.FaktTradeName, got.GetFaktTradeMethod())
	assert.Equal(t, contract.Customer.BIN, got.GetCustomer().GetBin())
	assert.Equal(t, contract.Supplier.BIN, got.GetSupplier().GetBin())
	assert.Equal(t, int32(contract.RegionID), got.GetRegionId())
	assert.Equal(t, int32(contract.Year), got.GetYear())

	require.Len(t, toProtoDumpingContracts([]analysis.DumpingContract{contract}), 1)
	assert.Nil(t, toProtoDumpingContracts(nil))
}
