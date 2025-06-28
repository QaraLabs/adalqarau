package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomerSupplierPair_JSONUnmarshal(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	reason := "High dependency ratio detected"
	expected := models.CustomerSupplierPair{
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

	assert.Equal(t, expected, pair)
}

func TestCustomerSupplierPair_JSONMarshal(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	var unmarshaled models.CustomerSupplierPair
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, pair, unmarshaled)
}

func TestCustomerSupplierPair_NilReason(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	expected := models.CustomerSupplierPair{
		ID:                 123,
		CustomerBIN:        "123456789123",
		SupplierBIN:        "987654321987",
		Count:              15,
		CustomerPercentage: 75.5,
		SupplierPercentage: 80.2,
		Customer:           models.Company{PID: 1},
		Supplier:           models.Company{PID: 2},
		Status:             models.Done,
		Reason:             nil,
		Hidden:             true,
	}

	assert.Equal(t, expected, pair)
}

func TestCustomerSupplierPair_ZeroValues(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	expected := models.CustomerSupplierPair{
		ID:                 0,
		CustomerBIN:        "",
		SupplierBIN:        "",
		Count:              0,
		CustomerPercentage: 0.0,
		SupplierPercentage: 0.0,
		Customer:           models.Company{},
		Supplier:           models.Company{},
		Status:             models.IndicatorStatus(0),
		Hidden:             false,
	}

	assert.Equal(t, expected, pair)
}
