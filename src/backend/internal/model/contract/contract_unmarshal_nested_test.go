package contract_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContract_UnmarshalJSON_WithNestedFields(t *testing.T) {
	t.Parallel()

	jsonData := `{
        "id": 42,
        "contractSum": "123.45",
        "faktSum": 67.89,
        "rootId": 100,
        "parentId": 200,
        "refContractYearTypeId": 3,
        "customerBin": "CUST",
        "supplierBiin": "SUPP",
        "crdate": "2024-01-01",
        "lastUpdateDate": "2024-01-02",
        "finYear": 2024,
        "refContractStatusId": 5,
        "refSubjectTypeId": 6,
        "refContractTypeId": 7,
        "customerLegalAddress": "Addr C",
        "supplierLegalAddress": "Addr S",
        "Supplier": {"pid": 1, "bin": "SUPP"},
        "Customer": {"pid": 2, "bin": "CUST"},
        "Acts": [{"typeAct": 11}],
        "contractNumberSys": "NR-1",
        "ContractPayment": [{"contractId": 42, "payDate": "2024-02-01", "paySum": "100.50"}],
        "regionId": 9,
        "FaktTradeMethods": {"nameRu": "Method"},
        "faktTradeName": "Method",
        "ContractUnits": [{"Plans": {"id": 555}}],
        "TrdBuy": {"totalSum": 999.9}
    }`

	var c contract.Contract
	err := json.Unmarshal([]byte(jsonData), &c)
	require.NoError(t, err)

	assert.Equal(t, int64(42), c.ID)
	assert.InDelta(t, 123.45, c.ContractSum, 0.0001)
	assert.InDelta(t, 67.89, c.FaktSum, 0.0001)
	assert.Equal(t, int64(100), c.RootID)
	assert.Equal(t, int64(200), c.ParentID)
	assert.Equal(t, int64(3), c.RefContractYearTypeID)
	assert.Equal(t, "CUST", c.CustomerBIN)
	assert.Equal(t, "SUPP", c.SupplierBIN)
	assert.Equal(t, "2024-01-01", c.CrDate)
	assert.Equal(t, "2024-01-02", c.LastUpdateDate)
	assert.Equal(t, 2024, c.FinYear)
	assert.Equal(t, int64(5), c.RefContractStatusID)
	assert.Equal(t, int64(6), c.RefSubjectTypeID)
	assert.Equal(t, int64(7), c.RefContractTypeID)
	assert.Equal(t, "Addr C", c.CustomerLegalAddress)
	assert.Equal(t, "Addr S", c.SupplierLegalAddress)
	// Nested objects
	require.Len(t, c.Acts, 1)
	assert.Equal(t, int64(11), c.Acts[0].TypeAct)
	assert.Equal(t, "NR-1", c.ContractNumberSys)
	require.Len(t, c.ContractPayments, 1)
	assert.Equal(t, int64(42), c.ContractPayments[0].ContractID)
	assert.Equal(t, "2024-02-01", c.ContractPayments[0].PayDate)
	assert.InDelta(t, 100.50, c.ContractPayments[0].PaySum, 0.0001)
	assert.Equal(t, int32(9), c.RegionID)
	assert.Equal(t, "Method", c.FaktTradeMethods.NameRu)
	assert.Equal(t, "Method", c.FaktTradeName)
	require.Len(t, c.ContractUnits, 1)
	require.NotNil(t, c.ContractUnits[0].Plans)
	assert.Equal(t, int64(555), c.ContractUnits[0].Plans.ID)
	assert.InDelta(t, 999.9, c.TrdBuy.TotalSum, 0.0001)
}
