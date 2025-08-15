package analysis_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContractDiff_JSONUnmarshal(t *testing.T) {
	t.Parallel()

	jsonData := `{
		"id": 123,
		"last_id": 456,
		"first_id": 789,
		"contract_sum_diff_percent": 15.5,
		"fakt_sum_diff_percent": 12.3,
		"max_diff_percent": 20.0,
		"calculated_at": "2023-06-15T10:30:00Z",
		"customer_bin": "123456789123",
		"supplier_bin": "987654321987",
		"first_contract_sum": 1000000.50,
		"last_contract_sum": 1155000.75,
		"first_fakt_sum": 900000.25,
		"last_fakt_sum": 1010700.50,
		"customer": {
			"pid": 1,
			"bin": "123456789123",
			"nameRu": "Customer Company"
		},
		"supplier": {
			"pid": 2,
			"bin": "987654321987",
			"nameRu": "Supplier Company"
		},
		"contract_count": 5,
		"region_id": 10,
		"fakt_trade_name": "Test Product",
		"status": 3,
		"reason": "No significant discrepancies found"
	}`

	var diff analysis.ContractDiff
	err := json.Unmarshal([]byte(jsonData), &diff)
	require.NoError(t, err)

	contractSumDiff := 15.5
	faktSumDiff := 12.3
	maxDiff := 20.0
	firstContractSum := 1000000.50
	lastContractSum := 1155000.75
	firstFaktSum := 900000.25
	lastFaktSum := 1010700.50
	reason := "No significant discrepancies found"

	expected := analysis.ContractDiff{
		ID:                     123,
		LastID:                 456,
		FirstID:                789,
		ContractSumDiffPercent: &contractSumDiff,
		FaktSumDiffPercent:     &faktSumDiff,
		MaxDiffPercent:         &maxDiff,
		CalculatedAt:           "2023-06-15T10:30:00Z",
		CustomerBIN:            "123456789123",
		SupplierBIN:            "987654321987",
		FirstContractSum:       &firstContractSum,
		LastContractSum:        &lastContractSum,
		FirstFaktSum:           &firstFaktSum,
		LastFaktSum:            &lastFaktSum,
		Customer: company.Company{
			PID:    1,
			BIN:    "123456789123",
			NameRu: "Customer Company",
		},
		Supplier: company.Company{
			PID:    2,
			BIN:    "987654321987",
			NameRu: "Supplier Company",
		},
		ContractCount: 5,
		RegionID:      10,
		FaktTradeName: "Test Product",
		Status:        common.Done,
		Reason:        &reason,
	}

	assert.Equal(t, expected, diff)
}

func TestContractDiff_JSONMarshal(t *testing.T) {
	t.Parallel()

	contractSumDiff := 15.5
	faktSumDiff := 12.3
	maxDiff := 20.0
	firstContractSum := 1000000.50
	lastContractSum := 1155000.75
	firstFaktSum := 900000.25
	lastFaktSum := 1010700.50
	reason := "Test reason"

	diff := analysis.ContractDiff{
		ID:                     123,
		LastID:                 456,
		FirstID:                789,
		ContractSumDiffPercent: &contractSumDiff,
		FaktSumDiffPercent:     &faktSumDiff,
		MaxDiffPercent:         &maxDiff,
		CalculatedAt:           "2023-06-15T10:30:00Z",
		CustomerBIN:            "123456789123",
		SupplierBIN:            "987654321987",
		FirstContractSum:       &firstContractSum,
		LastContractSum:        &lastContractSum,
		FirstFaktSum:           &firstFaktSum,
		LastFaktSum:            &lastFaktSum,
		Customer: company.Company{
			PID:    1,
			BIN:    "123456789123",
			NameRu: "Customer Company",
		},
		Supplier: company.Company{
			PID:    2,
			BIN:    "987654321987",
			NameRu: "Supplier Company",
		},
		ContractCount: 5,
		RegionID:      10,
		FaktTradeName: "Test Product",
		Status:        common.Done,
		Reason:        &reason,
	}

	jsonData, err := json.Marshal(diff)
	require.NoError(t, err)

	var unmarshaled analysis.ContractDiff
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, diff, unmarshaled)
}

func TestContractDiff_NilPointerFields(t *testing.T) {
	t.Parallel()

	jsonData := `{
		"id": 123,
		"last_id": 456,
		"first_id": 789,
		"customer": {"pid": 1},
		"supplier": {"pid": 2},
		"contract_count": 5,
		"region_id": 10,
		"fakt_trade_name": "Test Product",
		"status": 3
	}`

	var diff analysis.ContractDiff
	err := json.Unmarshal([]byte(jsonData), &diff)
	require.NoError(t, err)

	expected := analysis.ContractDiff{
		ID:      123,
		LastID:  456,
		FirstID: 789,
		Customer: company.Company{
			PID: 1,
		},
		Supplier: company.Company{
			PID: 2,
		},
		ContractCount: 5,
		RegionID:      10,
		FaktTradeName: "Test Product",
		Status:        common.Done,
	}

	assert.Equal(t, expected, diff)
}

func TestContractDiff_ToProto(t *testing.T) {
	t.Parallel()

	contractSumDiff := 15.5
	faktSumDiff := 12.3

	diff := analysis.ContractDiff{
		ID:                     123,
		LastID:                 456,
		FirstID:                789,
		ContractSumDiffPercent: &contractSumDiff,
		FaktSumDiffPercent:     &faktSumDiff,
		CustomerBIN:            "123456789123",
		SupplierBIN:            "987654321987",
		Customer: company.Company{
			PID:        1,
			BIN:        "123456789123",
			NameRu:     "Customer Company",
			FullNameRu: "Customer Company Full Name",
		},
		Supplier: company.Company{
			PID:        2,
			BIN:        "987654321987",
			NameRu:     "Supplier Company",
			FullNameRu: "Supplier Company Full Name",
		},
		RegionID:      10,
		FaktTradeName: "Test Product",
	}

	pbDiff := diff.ToProto()

	assert.Equal(t, int64(123), pbDiff.GetId())
	assert.Equal(t, int64(456), pbDiff.GetLastId())
	assert.Equal(t, int64(789), pbDiff.GetFirstId())
	assert.InDelta(t, 15.5, pbDiff.GetContractSumDiffPercent(), 0.001)
	assert.InDelta(t, 12.3, pbDiff.GetFaktSumDiffPercent(), 0.001)
	assert.Equal(t, "123456789123", pbDiff.GetCustomerBin())
	assert.Equal(t, "987654321987", pbDiff.GetSupplierBin())
	assert.Equal(t, int32(10), pbDiff.GetRegionId())
	assert.Equal(t, "Test Product", pbDiff.GetFaktTradeMethod())

	// Test Customer proto
	assert.NotNil(t, pbDiff.GetCustomer())
	assert.Equal(t, int64(1), pbDiff.GetCustomer().GetPid())
	assert.Equal(t, "123456789123", pbDiff.GetCustomer().GetBin())
	assert.Equal(t, "Customer Company", pbDiff.GetCustomer().GetName())
	assert.Equal(t, "Customer Company Full Name", pbDiff.GetCustomer().GetFullName())

	// Test Supplier proto
	assert.NotNil(t, pbDiff.GetSupplier())
	assert.Equal(t, int64(2), pbDiff.GetSupplier().GetPid())
	assert.Equal(t, "987654321987", pbDiff.GetSupplier().GetBin())
	assert.Equal(t, "Supplier Company", pbDiff.GetSupplier().GetName())
	assert.Equal(t, "Supplier Company Full Name", pbDiff.GetSupplier().GetFullName())
}

func TestContractDiff_ToProto_NilFields(t *testing.T) {
	t.Parallel()

	diff := analysis.ContractDiff{
		ID:                     100,
		LastID:                 200,
		FirstID:                300,
		ContractSumDiffPercent: nil,
		FaktSumDiffPercent:     nil,
		CustomerBIN:            "111111111111",
		SupplierBIN:            "222222222222",
		Customer:               company.Company{},
		Supplier:               company.Company{},
		RegionID:               5,
		FaktTradeName:          "",
	}

	pbDiff := diff.ToProto()

	assert.Equal(t, int64(100), pbDiff.GetId())
	assert.Equal(t, int64(200), pbDiff.GetLastId())
	assert.Equal(t, int64(300), pbDiff.GetFirstId())
	require.Empty(t, pbDiff.GetContractSumDiffPercent())
	require.Empty(t, pbDiff.GetFaktSumDiffPercent())
	assert.Equal(t, "111111111111", pbDiff.GetCustomerBin())
	assert.Equal(t, "222222222222", pbDiff.GetSupplierBin())
	assert.Equal(t, int32(5), pbDiff.GetRegionId())
	require.Empty(t, pbDiff.GetFaktTradeMethod())

	// Test empty Customer proto
	assert.NotNil(t, pbDiff.GetCustomer())
	require.Empty(t, pbDiff.GetCustomer().GetPid())
	require.Empty(t, pbDiff.GetCustomer().GetBin())
	require.Empty(t, pbDiff.GetCustomer().GetName())
	require.Empty(t, pbDiff.GetCustomer().GetFullName())

	// Test empty Supplier proto
	assert.NotNil(t, pbDiff.GetSupplier())
	require.Empty(t, pbDiff.GetSupplier().GetPid())
	require.Empty(t, pbDiff.GetSupplier().GetBin())
	require.Empty(t, pbDiff.GetSupplier().GetName())
	require.Empty(t, pbDiff.GetSupplier().GetFullName())
}
