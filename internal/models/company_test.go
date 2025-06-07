package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestCompany_JSONUnmarshal(t *testing.T) {
	jsonData := `{
		"pid": 12345,
		"bin": "123456789123",
		"iin": "123456789012",
		"inn": "123456789",
		"unp": "123456789",
		"nameRu": "Test Company",
		"fullNameRu": "Test Company Full Name",
		"email": "test@company.com",
		"phone": "+7 777 123 4567",
		"website": "https://testcompany.com",
		"countryCode": "KZ",
		"qvazi": 1,
		"customer": 1,
		"organizer": 0,
		"markNationalCompany": 1,
		"year": 2023,
		"supplier": 1,
		"typeSupplier": 2
	}`

	var company models.Company
	err := json.Unmarshal([]byte(jsonData), &company)
	if err != nil {
		t.Errorf("Failed to unmarshal Company: %v", err)
	}

	// Test field values
	if company.PID != 12345 {
		t.Errorf("Expected PID to be 12345, got %d", company.PID)
	}
	if company.BIN != "123456789123" {
		t.Errorf("Expected BIN to be '123456789123', got '%s'", company.BIN)
	}
	if company.IIN != "123456789012" {
		t.Errorf("Expected IIN to be '123456789012', got '%s'", company.IIN)
	}
	if company.NameRu != "Test Company" {
		t.Errorf("Expected NameRu to be 'Test Company', got '%s'", company.NameRu)
	}
	if company.Email != "test@company.com" {
		t.Errorf("Expected Email to be 'test@company.com', got '%s'", company.Email)
	}
	if company.CountryCode != "KZ" {
		t.Errorf("Expected CountryCode to be 'KZ', got '%s'", company.CountryCode)
	}
	if company.Year != 2023 {
		t.Errorf("Expected Year to be 2023, got %d", company.Year)
	}
}

func TestCompany_JSONMarshal(t *testing.T) {
	company := models.Company{
		PID:                 12345,
		BIN:                 "123456789123",
		IIN:                 "123456789012",
		INN:                 "123456789",
		UNP:                 "123456789",
		NameRu:              "Test Company",
		FullNameRu:          "Test Company Full Name",
		Email:               "test@company.com",
		Phone:               "+7 777 123 4567",
		Website:             "https://testcompany.com",
		CountryCode:         "KZ",
		Qvazi:               1,
		Customer:            1,
		Organizer:           0,
		MarkNationalCompany: 1,
		Year:                2023,
		Supplier:            1,
		TypeSupplier:        2,
	}

	jsonData, err := json.Marshal(company)
	if err != nil {
		t.Errorf("Failed to marshal Company: %v", err)
	}

	// Unmarshal back to verify
	var unmarshaled models.Company
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal marshaled Company: %v", err)
	}

	// Compare key fields
	if unmarshaled.PID != company.PID {
		t.Errorf(
			"PID mismatch after marshal/unmarshal: expected %d, got %d",
			company.PID,
			unmarshaled.PID,
		)
	}
	if unmarshaled.BIN != company.BIN {
		t.Errorf(
			"BIN mismatch after marshal/unmarshal: expected %s, got %s",
			company.BIN,
			unmarshaled.BIN,
		)
	}
	if unmarshaled.NameRu != company.NameRu {
		t.Errorf(
			"NameRu mismatch after marshal/unmarshal: expected %s, got %s",
			company.NameRu,
			unmarshaled.NameRu,
		)
	}
}

func TestCompany_EmptyFields(t *testing.T) {
	jsonData := `{
		"pid": 0,
		"bin": "",
		"iin": "",
		"nameRu": "",
		"email": "",
		"countryCode": "",
		"year": 0
	}`

	var company models.Company
	err := json.Unmarshal([]byte(jsonData), &company)
	if err != nil {
		t.Errorf("Failed to unmarshal Company with empty fields: %v", err)
	}

	if company.PID != 0 {
		t.Errorf("Expected PID to be 0, got %d", company.PID)
	}
	if company.BIN != "" {
		t.Errorf("Expected BIN to be empty, got '%s'", company.BIN)
	}
	if company.NameRu != "" {
		t.Errorf("Expected NameRu to be empty, got '%s'", company.NameRu)
	}
}
