package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDumpingContract_JSONUnmarshal(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	createdAt, _ := time.Parse(time.RFC3339, "2023-06-15T10:30:00Z")
	expected := models.DumpingContract{
		DumpingContractBase: models.DumpingContractBase{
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
		},
	}

	assert.Equal(t, expected, contract)
}

func TestDumpingContract_JSONMarshal(t *testing.T) {
	t.Parallel()

	createdAt, _ := time.Parse(time.RFC3339, "2023-06-15T10:30:00Z")

	contract := models.DumpingContract{
		DumpingContractBase: models.DumpingContractBase{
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
		},
	}

	jsonData, err := json.Marshal(contract)
	require.NoError(t, err)

	var unmarshaled models.DumpingContract
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, contract, unmarshaled)
}

func TestDumpingContract_EmptyOptionalFields(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	expected := models.DumpingContract{
		DumpingContractBase: models.DumpingContractBase{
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
			Reason:            "",
			CreatedAt:         time.Time{},
			Customer:          models.Company{PID: 1},
			Supplier:          models.Company{PID: 2},
		},
	}

	assert.Equal(t, expected, contract)
}

func TestDumpingContract_ZeroValues(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	expected := models.DumpingContract{
		DumpingContractBase: models.DumpingContractBase{
			ID:                0,
			ContractNumberSys: "",
			DumpingPercentage: 0.0,
			TotalPlannedSum:   0.0,
			TotalContractSum:  0.0,
			FaktTradeName:     "",
			CustomerBIN:       "",
			SupplierBIN:       "",
			RegionID:          0,
			Year:              0,
			Status:            0,
			Reason:            "",
			CreatedAt:         time.Time{},
			Customer:          models.Company{},
			Supplier:          models.Company{},
		},
	}

	assert.Equal(t, expected, contract)
}
