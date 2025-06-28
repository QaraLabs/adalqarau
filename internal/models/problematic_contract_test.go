package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProblematicContract_JSONUnmarshal(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	reason := "Payment delay detected"
	expected := models.ProblematicContract{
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

	assert.Equal(t, expected, contract)
}

func TestProblematicContract_JSONMarshal(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	var unmarshaled models.ProblematicContract
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, contract, unmarshaled)
}

func TestProblematicContract_EmptyActTypes(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	expected := models.ProblematicContract{
		ID:                123,
		ContractNumberSys: "SYS-2023-12345",
		CrDate:            "2023-06-15",
		PayDate:           "2023-07-15",
		ActTypes:          []string{},
		PaySum:            750000.50,
		CustomerBIN:       "123456789123",
		SupplierBIN:       "987654321987",
		Customer:          models.Company{PID: 1},
		Supplier:          models.Company{PID: 2},
		RegionID:          10,
		Year:              2023,
		FaktTradeName:     "Construction Services",
		Status:            models.Done,
		Reason:            nil,
	}

	assert.Equal(t, expected, contract)
	assert.NotNil(t, contract.ActTypes)
	assert.Empty(t, contract.ActTypes)
}

func TestProblematicContract_NullActTypes(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	expected := models.ProblematicContract{
		ID:                123,
		ContractNumberSys: "SYS-2023-12345",
		CrDate:            "2023-06-15",
		PayDate:           "2023-07-15",
		ActTypes:          nil,
		PaySum:            750000.50,
		CustomerBIN:       "123456789123",
		SupplierBIN:       "987654321987",
		Customer:          models.Company{PID: 1},
		Supplier:          models.Company{PID: 2},
		RegionID:          10,
		Year:              2023,
		FaktTradeName:     "Construction Services",
		Status:            models.Done,
	}

	assert.Equal(t, expected, contract)
}

func TestProblematicContract_ZeroValues(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	expected := models.ProblematicContract{
		ID:                0,
		ContractNumberSys: "",
		CrDate:            "",
		PayDate:           "",
		ActTypes:          []string{},
		PaySum:            0.0,
		CustomerBIN:       "",
		SupplierBIN:       "",
		Customer:          models.Company{},
		Supplier:          models.Company{},
		RegionID:          0,
		Year:              0,
		FaktTradeName:     "",
		Status:            models.IndicatorStatus(0),
	}

	assert.Equal(t, expected, contract)
}
