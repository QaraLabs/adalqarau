package acceleratedpayments

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProblematicContractMappings(t *testing.T) {
	t.Parallel()

	contract := analysis.ProblematicContract{
		ID: 789, ContractNumberSys: "N", CrDate: "2023-08-01", PayDate: "2023-09-01",
		ActTypes: []string{"X", "Y"}, PaySum: 50000.25,
		Customer: company.Company{PID: 30, BIN: "C"},
		Supplier: company.Company{PID: 40, BIN: "S"},
		RegionID: 15, Year: 2023, FaktTradeName: "method",
	}

	got := toProtoProblematicContract(contract)
	assert.Equal(t, contract.ID, got.GetId())
	assert.Equal(t, contract.ContractNumberSys, got.GetContractNumberSys())
	assert.Equal(t, contract.CrDate, got.GetCrdate())
	assert.Equal(t, contract.PayDate, got.GetPayDate())
	assert.Equal(t, contract.ActTypes, got.GetActTypes())
	assert.InDelta(t, contract.PaySum, got.GetPaySum(), 0.001)
	assert.Equal(t, contract.Customer.BIN, got.GetCustomer().GetBin())
	assert.Equal(t, contract.Supplier.BIN, got.GetSupplier().GetBin())
	assert.Equal(t, contract.RegionID, got.GetRegionId())
	assert.Equal(t, contract.Year, got.GetYear())
	assert.Equal(t, contract.FaktTradeName, got.GetFaktTradeMethod())

	require.Len(t, toProtoProblematicContracts([]analysis.ProblematicContract{contract}), 1)
	assert.Nil(t, toProtoProblematicContracts(nil))
}
