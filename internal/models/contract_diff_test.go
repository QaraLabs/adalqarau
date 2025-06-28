package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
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

	var diff models.ContractDiff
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

	expected := models.ContractDiff{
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
		Customer: models.Company{
			PID:    1,
			BIN:    "123456789123",
			NameRu: "Customer Company",
		},
		Supplier: models.Company{
			PID:    2,
			BIN:    "987654321987",
			NameRu: "Supplier Company",
		},
		ContractCount: 5,
		RegionID:      10,
		FaktTradeName: "Test Product",
		Status:        models.Done,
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

	diff := models.ContractDiff{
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
		Customer: models.Company{
			PID:    1,
			BIN:    "123456789123",
			NameRu: "Customer Company",
		},
		Supplier: models.Company{
			PID:    2,
			BIN:    "987654321987",
			NameRu: "Supplier Company",
		},
		ContractCount: 5,
		RegionID:      10,
		FaktTradeName: "Test Product",
		Status:        models.Done,
		Reason:        &reason,
	}

	jsonData, err := json.Marshal(diff)
	require.NoError(t, err)

	var unmarshaled models.ContractDiff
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

	var diff models.ContractDiff
	err := json.Unmarshal([]byte(jsonData), &diff)
	require.NoError(t, err)

	expected := models.ContractDiff{
		ID:      123,
		LastID:  456,
		FirstID: 789,
		Customer: models.Company{
			PID: 1,
		},
		Supplier: models.Company{
			PID: 2,
		},
		ContractCount: 5,
		RegionID:      10,
		FaktTradeName: "Test Product",
		Status:        models.Done,
	}

	assert.Equal(t, expected, diff)
}
