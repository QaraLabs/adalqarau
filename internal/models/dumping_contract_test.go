package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestDumpingContract_JSONUnmarshal(t *testing.T) {
	jsonData := `{
		"id": 123,
		"contract_number_sys": "SYS-2023-12345",
		"dumping_percentage": 25.5,
		"total_planned_sum": 1000000.50,
		"total_contract_sum": 750000.75,
		"fakt_trade_name": "Construction Materials",
		"customer_bin": "123456789123",
		"supplier_bin": "987654321987",
		"region_id": 10,
		"year": 2023,
		"status": 1,
		"reason": "Price significantly below market average",
		"created_at": "2023-06-15T10:30:00Z",
		"customer": {
			"pid": 1,
			"bin": "123456789123",
			"nameRu": "Customer Company",
			"email": "customer@example.com"
		},
		"supplier": {
			"pid": 2,
			"bin": "987654321987",
			"nameRu": "Supplier Company",
			"email": "supplier@example.com"
		}
	}`

	var contract models.DumpingContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	if err != nil {
		t.Errorf("Failed to unmarshal DumpingContract: %v", err)
	}

	if contract.ID != 123 {
		t.Errorf("Expected ID to be 123, got %d", contract.ID)
	}
	if contract.ContractNumberSys != "SYS-2023-12345" {
		t.Errorf(
			"Expected ContractNumberSys to be 'SYS-2023-12345', got '%s'",
			contract.ContractNumberSys,
		)
	}
	if contract.DumpingPercentage != 25.5 {
		t.Errorf("Expected DumpingPercentage to be 25.5, got %f", contract.DumpingPercentage)
	}
	if contract.TotalPlannedSum != 1000000.50 {
		t.Errorf("Expected TotalPlannedSum to be 1000000.50, got %f", contract.TotalPlannedSum)
	}
	if contract.TotalContractSum != 750000.75 {
		t.Errorf("Expected TotalContractSum to be 750000.75, got %f", contract.TotalContractSum)
	}
	if contract.FaktTradeName != "Construction Materials" {
		t.Errorf(
			"Expected FaktTradeName to be 'Construction Materials', got '%s'",
			contract.FaktTradeName,
		)
	}
	if contract.CustomerBIN != "123456789123" {
		t.Errorf("Expected CustomerBIN to be '123456789123', got '%s'", contract.CustomerBIN)
	}
	if contract.RegionID != 10 {
		t.Errorf("Expected RegionID to be 10, got %d", contract.RegionID)
	}
	if contract.Year != 2023 {
		t.Errorf("Expected Year to be 2023, got %d", contract.Year)
	}
	if contract.Status != 1 {
		t.Errorf("Expected Status to be 1, got %d", contract.Status)
	}
	if contract.Customer.BIN != "123456789123" {
		t.Errorf("Expected Customer BIN to be '123456789123', got '%s'", contract.Customer.BIN)
	}
	if contract.Supplier.BIN != "987654321987" {
		t.Errorf("Expected Supplier BIN to be '987654321987', got '%s'", contract.Supplier.BIN)
	}
}

func TestDumpingContract_JSONMarshal(t *testing.T) {
	createdAt, _ := time.Parse(time.RFC3339, "2023-06-15T10:30:00Z")

	contract := models.DumpingContract{
		ID:                123,
		ContractNumberSys: "SYS-2023-12345",
		DumpingPercentage: 25.5,
		TotalPlannedSum:   1000000.50,
		TotalContractSum:  750000.75,
		FaktTradeName:     "Construction Materials",
		CustomerBIN:       "123456789123",
		SupplierBIN:       "987654321987",
		RegionID:          10,
		Year:              2023,
		Status:            1,
		Reason:            "Price significantly below market average",
		CreatedAt:         createdAt,
		Customer: models.Company{
			PID:    1,
			BIN:    "123456789123",
			NameRu: "Customer Company",
			Email:  "customer@example.com",
		},
		Supplier: models.Company{
			PID:    2,
			BIN:    "987654321987",
			NameRu: "Supplier Company",
			Email:  "supplier@example.com",
		},
	}

	jsonData, err := json.Marshal(contract)
	if err != nil {
		t.Errorf("Failed to marshal DumpingContract: %v", err)
	}

	var unmarshaled models.DumpingContract
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal marshaled DumpingContract: %v", err)
	}

	if unmarshaled.ID != contract.ID {
		t.Errorf(
			"ID mismatch after marshal/unmarshal: expected %d, got %d",
			contract.ID,
			unmarshaled.ID,
		)
	}
	if unmarshaled.DumpingPercentage != contract.DumpingPercentage {
		t.Errorf(
			"DumpingPercentage mismatch after marshal/unmarshal: expected %f, got %f",
			contract.DumpingPercentage,
			unmarshaled.DumpingPercentage,
		)
	}
	if unmarshaled.Year != contract.Year {
		t.Errorf(
			"Year mismatch after marshal/unmarshal: expected %d, got %d",
			contract.Year,
			unmarshaled.Year,
		)
	}
}

func TestDumpingContract_EmptyOptionalFields(t *testing.T) {
	jsonData := `{
		"id": 123,
		"contract_number_sys": "SYS-2023-12345",
		"dumping_percentage": 25.5,
		"total_planned_sum": 1000000.50,
		"total_contract_sum": 750000.75,
		"fakt_trade_name": "Construction Materials",
		"customer_bin": "123456789123",
		"supplier_bin": "987654321987",
		"region_id": 10,
		"year": 2023,
		"status": 1,
		"customer": {"pid": 1},
		"supplier": {"pid": 2}
	}`

	var contract models.DumpingContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	if err != nil {
		t.Errorf("Failed to unmarshal DumpingContract with empty optional fields: %v", err)
	}

	if contract.Reason != "" {
		t.Errorf("Expected Reason to be empty, got '%s'", contract.Reason)
	}
	if !contract.CreatedAt.IsZero() {
		t.Errorf("Expected CreatedAt to be zero time, got %v", contract.CreatedAt)
	}
}

func TestDumpingContract_ZeroValues(t *testing.T) {
	jsonData := `{
		"id": 0,
		"contract_number_sys": "",
		"dumping_percentage": 0.0,
		"total_planned_sum": 0.0,
		"total_contract_sum": 0.0,
		"fakt_trade_name": "",
		"customer_bin": "",
		"supplier_bin": "",
		"region_id": 0,
		"year": 0,
		"status": 0,
		"customer": {},
		"supplier": {}
	}`

	var contract models.DumpingContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	if err != nil {
		t.Errorf("Failed to unmarshal DumpingContract with zero values: %v", err)
	}

	if contract.ID != 0 {
		t.Errorf("Expected ID to be 0, got %d", contract.ID)
	}
	if contract.DumpingPercentage != 0.0 {
		t.Errorf("Expected DumpingPercentage to be 0.0, got %f", contract.DumpingPercentage)
	}
	if contract.Year != 0 {
		t.Errorf("Expected Year to be 0, got %d", contract.Year)
	}
}
