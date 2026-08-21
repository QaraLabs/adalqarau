package contractfragmentation

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContractFragmentationMappings(t *testing.T) {
	t.Parallel()

	name := "TRU"
	item := analysis.ContractFragmentation{
		ID: 1, Customer: company.Company{BIN: "C"}, Supplier: company.Company{BIN: "S"},
		RefEnstruCode: "code", RefEnstruName: &name, FaktTradeName: "method",
		RegionID: 2, Year: 2026, MonthStart: 1, MonthEnd: 2,
		TotalSum: 30, AvgMonthSum: 15, MonthsCount: 2, ContractCount: 1,
		MonthSums: map[int32]float64{1: 10, 2: 20},
		Contracts: []analysis.ContractFragmentationContract{{
			ID: 4, ContractNumberSys: "N", ContractDate: "2026-01-01",
			ContractSum: 30, FaktSum: 29, PaySum: 28, PayDate: "2026-02-01",
			Payments: []analysis.ContractFragmentationPayment{{PayDate: "2026-02-01", PaySum: 28}},
		}},
	}

	got := toProtoContractFragmentation(item)
	assert.Equal(t, item.ID, got.GetId())
	assert.Equal(t, item.Customer.BIN, got.GetCustomer().GetBin())
	assert.Equal(t, item.Supplier.BIN, got.GetSupplier().GetBin())
	assert.Equal(t, item.RefEnstruCode, got.GetRefEnstruCode())
	assert.Equal(t, name, got.GetRefEnstruName())
	assert.Equal(t, item.MonthSums, got.GetMonthSums())
	require.Len(t, got.GetContracts(), 1)
	require.Len(t, got.GetContracts()[0].GetPayments(), 1)
	assert.Equal(t, float64(28), got.GetContracts()[0].GetPayments()[0].GetPaySum())
	assert.Nil(t, toProtoContractFragmentationContracts(nil))
	assert.Nil(t, toProtoContractFragmentationPayments(nil))
}
