package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestCustomerSupplierPair_JSONUnmarshal(t *testing.T) {
	jsonData := `{
		"id": 123,
		"customer_bin": "123456789123",
		"supplier_bin": "987654321987",
		"count": 15,
		"customer_percentage": 75.5,
		"supplier_percentage": 80.2,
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
		"status": 2,
		"reason": "High dependency ratio detected",
		"hidden": false
	}`

	var pair models.CustomerSupplierPair
	err := json.Unmarshal([]byte(jsonData), &pair)
	if err != nil {
		t.Errorf("Failed to unmarshal CustomerSupplierPair: %v", err)
	}

	if pair.ID != 123 {
		t.Errorf("Expected ID to be 123, got %d", pair.ID)
	}
	if pair.CustomerBIN != "123456789123" {
		t.Errorf("Expected CustomerBIN to be '123456789123', got '%s'", pair.CustomerBIN)
	}
	if pair.SupplierBIN != "987654321987" {
		t.Errorf("Expected SupplierBIN to be '987654321987', got '%s'", pair.SupplierBIN)
	}
	if pair.Count != 15 {
		t.Errorf("Expected Count to be 15, got %d", pair.Count)
	}
	if pair.CustomerPercentage != 75.5 {
		t.Errorf("Expected CustomerPercentage to be 75.5, got %f", pair.CustomerPercentage)
	}
	if pair.SupplierPercentage != 80.2 {
		t.Errorf("Expected SupplierPercentage to be 80.2, got %f", pair.SupplierPercentage)
	}
	if pair.Customer.BIN != "123456789123" {
		t.Errorf("Expected Customer BIN to be '123456789123', got '%s'", pair.Customer.BIN)
	}
	if pair.Supplier.BIN != "987654321987" {
		t.Errorf("Expected Supplier BIN to be '987654321987', got '%s'", pair.Supplier.BIN)
	}
	if pair.Status != models.InProgress {
		t.Errorf("Expected Status to be InProgress, got %v", pair.Status)
	}
	if pair.Reason == nil || *pair.Reason != "High dependency ratio detected" {
		t.Errorf("Expected Reason to be 'High dependency ratio detected', got %v", pair.Reason)
	}
	if pair.Hidden != false {
		t.Errorf("Expected Hidden to be false, got %t", pair.Hidden)
	}
}

func TestCustomerSupplierPair_JSONMarshal(t *testing.T) {
	reason := "Test reason"
	pair := models.CustomerSupplierPair{
		ID:                 123,
		CustomerBIN:        "123456789123",
		SupplierBIN:        "987654321987",
		Count:              15,
		CustomerPercentage: 75.5,
		SupplierPercentage: 80.2,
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
		Status: models.InProgress,
		Reason: &reason,
		Hidden: false,
	}

	jsonData, err := json.Marshal(pair)
	if err != nil {
		t.Errorf("Failed to marshal CustomerSupplierPair: %v", err)
	}

	var unmarshaled models.CustomerSupplierPair
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal marshaled CustomerSupplierPair: %v", err)
	}

	if unmarshaled.ID != pair.ID {
		t.Errorf(
			"ID mismatch after marshal/unmarshal: expected %d, got %d",
			pair.ID,
			unmarshaled.ID,
		)
	}
	if unmarshaled.Count != pair.Count {
		t.Errorf(
			"Count mismatch after marshal/unmarshal: expected %d, got %d",
			pair.Count,
			unmarshaled.Count,
		)
	}
	if unmarshaled.CustomerPercentage != pair.CustomerPercentage {
		t.Errorf(
			"CustomerPercentage mismatch after marshal/unmarshal: expected %f, got %f",
			pair.CustomerPercentage,
			unmarshaled.CustomerPercentage,
		)
	}
}

func TestCustomerSupplierPair_NilReason(t *testing.T) {
	jsonData := `{
		"id": 123,
		"customer_bin": "123456789123",
		"supplier_bin": "987654321987",
		"count": 15,
		"customer_percentage": 75.5,
		"supplier_percentage": 80.2,
		"customer": {"pid": 1},
		"supplier": {"pid": 2},
		"status": 3,
		"hidden": true
	}`

	var pair models.CustomerSupplierPair
	err := json.Unmarshal([]byte(jsonData), &pair)
	if err != nil {
		t.Errorf("Failed to unmarshal CustomerSupplierPair with nil reason: %v", err)
	}

	if pair.Reason != nil {
		t.Errorf("Expected Reason to be nil, got %v", pair.Reason)
	}
	if pair.Hidden != true {
		t.Errorf("Expected Hidden to be true, got %t", pair.Hidden)
	}
	if pair.Status != models.Done {
		t.Errorf("Expected Status to be Done, got %v", pair.Status)
	}
}

func TestCustomerSupplierPair_ZeroValues(t *testing.T) {
	jsonData := `{
		"id": 0,
		"customer_bin": "",
		"supplier_bin": "",
		"count": 0,
		"customer_percentage": 0.0,
		"supplier_percentage": 0.0,
		"customer": {},
		"supplier": {},
		"status": 0,
		"hidden": false
	}`

	var pair models.CustomerSupplierPair
	err := json.Unmarshal([]byte(jsonData), &pair)
	if err != nil {
		t.Errorf("Failed to unmarshal CustomerSupplierPair with zero values: %v", err)
	}

	if pair.ID != 0 {
		t.Errorf("Expected ID to be 0, got %d", pair.ID)
	}
	if pair.Count != 0 {
		t.Errorf("Expected Count to be 0, got %d", pair.Count)
	}
	if pair.CustomerPercentage != 0.0 {
		t.Errorf("Expected CustomerPercentage to be 0.0, got %f", pair.CustomerPercentage)
	}
}
