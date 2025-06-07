package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestPlan_JSONUnmarshal(t *testing.T) {
	jsonData := `{
		"id": 123,
		"contractId": 456,
		"rootrecordId": 789,
		"refTradeMethodsId": 1,
		"refUnitsCode": "PCE",
		"codeGu": "12345",
		"count": 100.5,
		"price": 1500.75,
		"amount": 150825.375,
		"refMonthsId": 6,
		"refPlnPointStatusId": 2,
		"refSubjectTypeId": 3,
		"refEnstruCode": "ENSTRU001",
		"refEnstruId": 10,
		"dateCreate": "2023-06-15",
		"timestamp": "2023-06-15T10:30:00Z",
		"refPointTypeId": 1,
		"descRu": "Test product description",
		"extraDescRu": "Additional description",
		"sum1": 150825.375,
		"supplyDateRu": "2023-12-31",
		"prepayment": 30000.0,
		"refJustificationId": 5,
		"refAmendmentAgreemTypeId": 2,
		"createdinActId": 100,
		"isActive": 1,
		"activeActId": 200,
		"isDeleted": 0,
		"plnPointYear": 2023,
		"refAmendmAgreemJustifId": 7
	}`

	var plan models.Plan
	err := json.Unmarshal([]byte(jsonData), &plan)
	if err != nil {
		t.Errorf("Failed to unmarshal Plan: %v", err)
	}

	if plan.ID != 123 {
		t.Errorf("Expected ID to be 123, got %d", plan.ID)
	}
	if plan.ContractID != 456 {
		t.Errorf("Expected ContractID to be 456, got %d", plan.ContractID)
	}
	if plan.RefUnitsCode != "PCE" {
		t.Errorf("Expected RefUnitsCode to be 'PCE', got '%s'", plan.RefUnitsCode)
	}
	if plan.Count != 100.5 {
		t.Errorf("Expected Count to be 100.5, got %f", plan.Count)
	}
	if plan.Price != 1500.75 {
		t.Errorf("Expected Price to be 1500.75, got %f", plan.Price)
	}
	if plan.Amount != 150825.375 {
		t.Errorf("Expected Amount to be 150825.375, got %f", plan.Amount)
	}
	if plan.DescRu != "Test product description" {
		t.Errorf("Expected DescRu to be 'Test product description', got '%s'", plan.DescRu)
	}
	if plan.IsActive != 1 {
		t.Errorf("Expected IsActive to be 1, got %d", plan.IsActive)
	}
	if plan.PlnPointYear != 2023 {
		t.Errorf("Expected PlnPointYear to be 2023, got %d", plan.PlnPointYear)
	}
}

func TestPlan_JSONMarshal(t *testing.T) {
	plan := models.Plan{
		ID:                       123,
		ContractID:               456,
		RootrecordID:             789,
		RefTradeMethodsID:        1,
		RefUnitsCode:             "PCE",
		CodeGu:                   "12345",
		Count:                    100.5,
		Price:                    1500.75,
		Amount:                   150825.375,
		RefMonthsID:              6,
		RefPlnPointStatusID:      2,
		RefSubjectTypeID:         3,
		RefEnstruCode:            "ENSTRU001",
		RefEnstruID:              10,
		DateCreate:               "2023-06-15",
		Timestamp:                "2023-06-15T10:30:00Z",
		RefPointTypeID:           1,
		DescRu:                   "Test product description",
		ExtraDescRu:              "Additional description",
		Sum1:                     150825.375,
		SupplyDateRu:             "2023-12-31",
		Prepayment:               30000.0,
		RefJustificationID:       5,
		RefAmendmentAgreemTypeID: 2,
		CreatedinActID:           100,
		IsActive:                 1,
		ActiveActID:              200,
		IsDeleted:                0,
		PlnPointYear:             2023,
		RefAmendmAgreemJustifID:  7,
	}

	jsonData, err := json.Marshal(plan)
	if err != nil {
		t.Errorf("Failed to marshal Plan: %v", err)
	}

	var unmarshaled models.Plan
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal marshaled Plan: %v", err)
	}

	if unmarshaled.ID != plan.ID {
		t.Errorf(
			"ID mismatch after marshal/unmarshal: expected %d, got %d",
			plan.ID,
			unmarshaled.ID,
		)
	}
	if unmarshaled.ContractID != plan.ContractID {
		t.Errorf(
			"ContractID mismatch after marshal/unmarshal: expected %d, got %d",
			plan.ContractID,
			unmarshaled.ContractID,
		)
	}
	if unmarshaled.Count != plan.Count {
		t.Errorf(
			"Count mismatch after marshal/unmarshal: expected %f, got %f",
			plan.Count,
			unmarshaled.Count,
		)
	}
	if unmarshaled.Price != plan.Price {
		t.Errorf(
			"Price mismatch after marshal/unmarshal: expected %f, got %f",
			plan.Price,
			unmarshaled.Price,
		)
	}
}

func TestPlan_ZeroValues(t *testing.T) {
	jsonData := `{
		"id": 0,
		"contractId": 0,
		"count": 0.0,
		"price": 0.0,
		"amount": 0.0,
		"isActive": 0,
		"isDeleted": 0,
		"plnPointYear": 0
	}`

	var plan models.Plan
	err := json.Unmarshal([]byte(jsonData), &plan)
	if err != nil {
		t.Errorf("Failed to unmarshal Plan with zero values: %v", err)
	}

	if plan.ID != 0 {
		t.Errorf("Expected ID to be 0, got %d", plan.ID)
	}
	if plan.Count != 0.0 {
		t.Errorf("Expected Count to be 0.0, got %f", plan.Count)
	}
	if plan.Price != 0.0 {
		t.Errorf("Expected Price to be 0.0, got %f", plan.Price)
	}
	if plan.IsActive != 0 {
		t.Errorf("Expected IsActive to be 0, got %d", plan.IsActive)
	}
}
