package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestProblematicContract_JSONUnmarshal(t *testing.T) {
	jsonData := `{
		"id": 123,
		"contract_number_sys": "SYS-2023-12345",
		"crdate": "2023-06-15",
		"pay_date": "2023-07-15",
		"act_types": ["Type A", "Type B", "Type C"],
		"pay_sum": 750000.50,
		"customer_bin": "123456789123",
		"supplier_bin": "987654321987",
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
		},
		"region_id": 10,
		"year": 2023,
		"fakt_trade_name": "Construction Services",
		"status": 2,
		"reason": "Payment delay detected"
	}`

	var contract models.ProblematicContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	if err != nil {
		t.Errorf("Failed to unmarshal ProblematicContract: %v", err)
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
	if contract.CrDate != "2023-06-15" {
		t.Errorf("Expected CrDate to be '2023-06-15', got '%s'", contract.CrDate)
	}
	if contract.PayDate != "2023-07-15" {
		t.Errorf("Expected PayDate to be '2023-07-15', got '%s'", contract.PayDate)
	}
	if len(contract.ActTypes) != 3 {
		t.Errorf("Expected ActTypes to have 3 elements, got %d", len(contract.ActTypes))
	}
	if contract.ActTypes[0] != "Type A" || contract.ActTypes[1] != "Type B" ||
		contract.ActTypes[2] != "Type C" {
		t.Errorf(
			"Expected ActTypes to be ['Type A', 'Type B', 'Type C'], got %v",
			contract.ActTypes,
		)
	}
	if contract.PaySum != 750000.50 {
		t.Errorf("Expected PaySum to be 750000.50, got %f", contract.PaySum)
	}
	if contract.CustomerBIN != "123456789123" {
		t.Errorf("Expected CustomerBIN to be '123456789123', got '%s'", contract.CustomerBIN)
	}
	if contract.SupplierBIN != "987654321987" {
		t.Errorf("Expected SupplierBIN to be '987654321987', got '%s'", contract.SupplierBIN)
	}
	if contract.Customer.BIN != "123456789123" {
		t.Errorf("Expected Customer BIN to be '123456789123', got '%s'", contract.Customer.BIN)
	}
	if contract.Supplier.BIN != "987654321987" {
		t.Errorf("Expected Supplier BIN to be '987654321987', got '%s'", contract.Supplier.BIN)
	}
	if contract.RegionID != 10 {
		t.Errorf("Expected RegionID to be 10, got %d", contract.RegionID)
	}
	if contract.Year != 2023 {
		t.Errorf("Expected Year to be 2023, got %d", contract.Year)
	}
	if contract.FaktTradeName != "Construction Services" {
		t.Errorf(
			"Expected FaktTradeName to be 'Construction Services', got '%s'",
			contract.FaktTradeName,
		)
	}
	if contract.Status != models.InProgress {
		t.Errorf("Expected Status to be InProgress, got %v", contract.Status)
	}
	if contract.Reason == nil || *contract.Reason != "Payment delay detected" {
		t.Errorf("Expected Reason to be 'Payment delay detected', got %v", contract.Reason)
	}
}

func TestProblematicContract_JSONMarshal(t *testing.T) {
	reason := "Test reason"
	contract := models.ProblematicContract{
		ID:                123,
		ContractNumberSys: "SYS-2023-12345",
		CrDate:            "2023-06-15",
		PayDate:           "2023-07-15",
		ActTypes:          []string{"Type A", "Type B", "Type C"},
		PaySum:            750000.50,
		CustomerBIN:       "123456789123",
		SupplierBIN:       "987654321987",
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
		RegionID:      10,
		Year:          2023,
		FaktTradeName: "Construction Services",
		Status:        models.InProgress,
		Reason:        &reason,
	}

	jsonData, err := json.Marshal(contract)
	if err != nil {
		t.Errorf("Failed to marshal ProblematicContract: %v", err)
	}

	var unmarshaled models.ProblematicContract
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal marshaled ProblematicContract: %v", err)
	}

	if unmarshaled.ID != contract.ID {
		t.Errorf(
			"ID mismatch after marshal/unmarshal: expected %d, got %d",
			contract.ID,
			unmarshaled.ID,
		)
	}
	if unmarshaled.PaySum != contract.PaySum {
		t.Errorf(
			"PaySum mismatch after marshal/unmarshal: expected %f, got %f",
			contract.PaySum,
			unmarshaled.PaySum,
		)
	}
	if len(unmarshaled.ActTypes) != len(contract.ActTypes) {
		t.Errorf(
			"ActTypes length mismatch after marshal/unmarshal: expected %d, got %d",
			len(contract.ActTypes),
			len(unmarshaled.ActTypes),
		)
	}
}

func TestProblematicContract_EmptyActTypes(t *testing.T) {
	jsonData := `{
		"id": 123,
		"contract_number_sys": "SYS-2023-12345",
		"crdate": "2023-06-15",
		"pay_date": "2023-07-15",
		"act_types": [],
		"pay_sum": 750000.50,
		"customer_bin": "123456789123",
		"supplier_bin": "987654321987",
		"customer": {"pid": 1},
		"supplier": {"pid": 2},
		"region_id": 10,
		"year": 2023,
		"fakt_trade_name": "Construction Services",
		"status": 3
	}`

	var contract models.ProblematicContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	if err != nil {
		t.Errorf("Failed to unmarshal ProblematicContract with empty ActTypes: %v", err)
	}

	if contract.ActTypes == nil {
		t.Errorf("Expected ActTypes to be empty slice, got nil")
	}
	if len(contract.ActTypes) != 0 {
		t.Errorf("Expected ActTypes to be empty, got %v", contract.ActTypes)
	}
	if contract.Reason != nil {
		t.Errorf("Expected Reason to be nil, got %v", contract.Reason)
	}
}

func TestProblematicContract_NullActTypes(t *testing.T) {
	jsonData := `{
		"id": 123,
		"contract_number_sys": "SYS-2023-12345",
		"crdate": "2023-06-15",
		"pay_date": "2023-07-15",
		"act_types": null,
		"pay_sum": 750000.50,
		"customer_bin": "123456789123",
		"supplier_bin": "987654321987",
		"customer": {"pid": 1},
		"supplier": {"pid": 2},
		"region_id": 10,
		"year": 2023,
		"fakt_trade_name": "Construction Services",
		"status": 3
	}`

	var contract models.ProblematicContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	if err != nil {
		t.Errorf("Failed to unmarshal ProblematicContract with null ActTypes: %v", err)
	}

	if contract.ActTypes != nil {
		t.Errorf("Expected ActTypes to be nil, got %v", contract.ActTypes)
	}
}

func TestProblematicContract_ZeroValues(t *testing.T) {
	jsonData := `{
		"id": 0,
		"contract_number_sys": "",
		"crdate": "",
		"pay_date": "",
		"act_types": [],
		"pay_sum": 0.0,
		"customer_bin": "",
		"supplier_bin": "",
		"customer": {},
		"supplier": {},
		"region_id": 0,
		"year": 0,
		"fakt_trade_name": "",
		"status": 0
	}`

	var contract models.ProblematicContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	if err != nil {
		t.Errorf("Failed to unmarshal ProblematicContract with zero values: %v", err)
	}

	if contract.ID != 0 {
		t.Errorf("Expected ID to be 0, got %d", contract.ID)
	}
	if contract.PaySum != 0.0 {
		t.Errorf("Expected PaySum to be 0.0, got %f", contract.PaySum)
	}
	if contract.Year != 0 {
		t.Errorf("Expected Year to be 0, got %d", contract.Year)
	}
}
