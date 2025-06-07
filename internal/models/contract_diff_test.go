package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestContractDiff_JSONUnmarshal(t *testing.T) {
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
	if err != nil {
		t.Errorf("Failed to unmarshal ContractDiff: %v", err)
	}

	if diff.ID != 123 {
		t.Errorf("Expected ID to be 123, got %d", diff.ID)
	}
	if diff.LastID != 456 {
		t.Errorf("Expected LastID to be 456, got %d", diff.LastID)
	}
	if diff.FirstID != 789 {
		t.Errorf("Expected FirstID to be 789, got %d", diff.FirstID)
	}
	if diff.ContractSumDiffPercent == nil || *diff.ContractSumDiffPercent != 15.5 {
		t.Errorf("Expected ContractSumDiffPercent to be 15.5, got %v", diff.ContractSumDiffPercent)
	}
	if diff.Customer.BIN != "123456789123" {
		t.Errorf("Expected Customer BIN to be '123456789123', got '%s'", diff.Customer.BIN)
	}
	if diff.Supplier.BIN != "987654321987" {
		t.Errorf("Expected Supplier BIN to be '987654321987', got '%s'", diff.Supplier.BIN)
	}
	if diff.ContractCount != 5 {
		t.Errorf("Expected ContractCount to be 5, got %d", diff.ContractCount)
	}
	if diff.Status != models.Done {
		t.Errorf("Expected Status to be Done, got %v", diff.Status)
	}
	if diff.Reason == nil || *diff.Reason != "No significant discrepancies found" {
		t.Errorf("Expected Reason to be 'No significant discrepancies found', got %v", diff.Reason)
	}
}

func TestContractDiff_JSONMarshal(t *testing.T) {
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
	if err != nil {
		t.Errorf("Failed to marshal ContractDiff: %v", err)
	}

	var unmarshaled models.ContractDiff
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal marshaled ContractDiff: %v", err)
	}

	if unmarshaled.ID != diff.ID {
		t.Errorf(
			"ID mismatch after marshal/unmarshal: expected %d, got %d",
			diff.ID,
			unmarshaled.ID,
		)
	}
	if unmarshaled.ContractCount != diff.ContractCount {
		t.Errorf(
			"ContractCount mismatch after marshal/unmarshal: expected %d, got %d",
			diff.ContractCount,
			unmarshaled.ContractCount,
		)
	}
}

func TestContractDiff_NilPointerFields(t *testing.T) {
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
	if err != nil {
		t.Errorf("Failed to unmarshal ContractDiff with nil pointers: %v", err)
	}

	if diff.ContractSumDiffPercent != nil {
		t.Errorf("Expected ContractSumDiffPercent to be nil, got %v", diff.ContractSumDiffPercent)
	}
	if diff.Reason != nil {
		t.Errorf("Expected Reason to be nil, got %v", diff.Reason)
	}
	if diff.FirstContractSum != nil {
		t.Errorf("Expected FirstContractSum to be nil, got %v", diff.FirstContractSum)
	}
}
