package protomapping_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContractsToProto(t *testing.T) {
	t.Parallel()

	contracts := []contract.Contract{
		{
			ID: 1, ContractSum: 1000.50, FaktSum: 950.25, RootID: 10, ParentID: 20,
			CustomerBIN: "123456789012", SupplierBIN: "987654321098",
			CrDate: "2023-01-01", LastUpdateDate: "2023-01-02", FinYear: 2023,
			FaktTradeName: "Из одного источника", FaktTradeNameKk: "Бір көзден",
		},
		{
			ID: 2, ContractSum: 2000.75, FaktSum: 1950.50, RootID: 30, ParentID: 40,
			CustomerBIN: "456789123456", SupplierBIN: "654321987654",
			CrDate: "2023-02-01", LastUpdateDate: "2023-02-02", FinYear: 2023,
			FaktTradeName: "Открытый конкурс", FaktTradeNameKk: "Ашық конкурс",
		},
	}

	got := protomapping.ContractsToProto(contracts)
	require.Len(t, got, 2)
	assert.Equal(t, int64(1), got[0].GetId())
	assert.InDelta(t, 1000.50, got[0].GetContractSum(), 0.001)
	assert.InDelta(t, 950.25, got[0].GetFaktSum(), 0.001)
	assert.Equal(t, int64(10), got[0].GetRootId())
	assert.Equal(t, int64(20), got[0].GetParentId())
	assert.Equal(t, "123456789012", got[0].GetCustomerBin())
	assert.Equal(t, "987654321098", got[0].GetSupplierBin())
	assert.Equal(t, "2023-01-01", got[0].GetCrdate())
	assert.Equal(t, "2023-01-02", got[0].GetLastUpdateDate())
	assert.Equal(t, int32(2023), got[0].GetFinYear())
	assert.Equal(t, "Из одного источника", got[0].GetFaktTradeMethod())
	assert.Equal(t, "Бір көзден", got[0].GetFaktTradeMethodKk())
	assert.Equal(t, int64(2), got[1].GetId())
	assert.Equal(t, "Открытый конкурс", got[1].GetFaktTradeMethod())
	assert.Equal(t, "Ашық конкурс", got[1].GetFaktTradeMethodKk())
}

func TestContractsToProtoPreservesEmptyShape(t *testing.T) {
	t.Parallel()

	var contracts []contract.Contract
	assert.Empty(t, protomapping.ContractsToProto(contracts))
}
