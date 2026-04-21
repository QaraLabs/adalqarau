package analysis_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"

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

	var contract analysis.DumpingContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	require.NoError(t, err)

	createdAt, _ := time.Parse(time.RFC3339, "2023-06-15T10:30:00Z")
	expected := analysis.DumpingContract{
		DumpingContractBase: analysis.DumpingContractBase{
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
			Customer: company.Company{
				PID:    1,
				BIN:    "123456789123",
				NameRu: "Customer Company",
				Email:  "customer@example.com",
			},
			Supplier: company.Company{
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

	contract := analysis.DumpingContract{
		DumpingContractBase: analysis.DumpingContractBase{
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
			Customer: company.Company{
				PID:    1,
				BIN:    "123456789123",
				NameRu: "Customer Company",
				Email:  "customer@example.com",
			},
			Supplier: company.Company{
				PID:    2,
				BIN:    "987654321987",
				NameRu: "Supplier Company",
				Email:  "supplier@example.com",
			},
		},
	}

	jsonData, err := json.Marshal(contract)
	require.NoError(t, err)

	var unmarshaled analysis.DumpingContract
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

	var contract analysis.DumpingContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	require.NoError(t, err)

	expected := analysis.DumpingContract{
		DumpingContractBase: analysis.DumpingContractBase{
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
			Customer:          company.Company{PID: 1},
			Supplier:          company.Company{PID: 2},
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

	var contract analysis.DumpingContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	require.NoError(t, err)

	expected := analysis.DumpingContract{
		DumpingContractBase: analysis.DumpingContractBase{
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
			Customer:          company.Company{},
			Supplier:          company.Company{},
		},
	}

	assert.Equal(t, expected, contract)
}

func TestDumpingContract_ToProto(t *testing.T) {
	t.Parallel()

	contract := analysis.DumpingContract{
		DumpingContractBase: analysis.DumpingContractBase{
			ID:                123,
			DumpingPercentage: 15.5,
			TotalPlannedSum:   100000.50,
			TotalContractSum:  95000.25,
			FaktTradeName:     "Test Trade Method",
			Customer: company.Company{
				PID:        1,
				BIN:        "123456789123",
				NameRu:     "Customer Company",
				FullNameRu: "Customer Company Full",
			},
			Supplier: company.Company{
				PID:        2,
				BIN:        "987654321987",
				NameRu:     "Supplier Company",
				FullNameRu: "Supplier Company Full",
			},
		},
	}

	proto := contract.ToProto()

	assert.Equal(t, int64(123), proto.GetId())
	assert.InDelta(t, 15.5, proto.GetDumpingPercentage(), 0.001)
	assert.InDelta(t, 100000.50, proto.GetTotalPlannedSum(), 0.001)
	assert.InDelta(t, 95000.25, proto.GetTotalContractSum(), 0.001)
	assert.Equal(t, "Test Trade Method", proto.GetFaktTradeMethod())

	// Test Customer proto
	assert.NotNil(t, proto.GetCustomer())
	assert.Equal(t, int64(1), proto.GetCustomer().GetPid())
	assert.Equal(t, "123456789123", proto.GetCustomer().GetBin())
	assert.Equal(t, "Customer Company", proto.GetCustomer().GetName())
	assert.Equal(t, "Customer Company Full", proto.GetCustomer().GetFullName())

	// Test Supplier proto
	assert.NotNil(t, proto.GetSupplier())
	assert.Equal(t, int64(2), proto.GetSupplier().GetPid())
	assert.Equal(t, "987654321987", proto.GetSupplier().GetBin())
	assert.Equal(t, "Supplier Company", proto.GetSupplier().GetName())
	assert.Equal(t, "Supplier Company Full", proto.GetSupplier().GetFullName())
}

func TestDumpingContract_ToProto_EmptyFields(t *testing.T) {
	t.Parallel()

	contract := analysis.DumpingContract{}

	proto := contract.ToProto()

	require.Empty(t, proto.GetId())
	require.Empty(t, proto.GetDumpingPercentage())
	require.Empty(t, proto.GetTotalPlannedSum())
	require.Empty(t, proto.GetTotalContractSum())
	require.Empty(t, proto.GetFaktTradeMethod())

	// Test empty Customer proto
	assert.NotNil(t, proto.GetCustomer())
	require.Empty(t, proto.GetCustomer().GetPid())
	require.Empty(t, proto.GetCustomer().GetBin())
	require.Empty(t, proto.GetCustomer().GetName())
	require.Empty(t, proto.GetCustomer().GetFullName())

	// Test empty Supplier proto
	assert.NotNil(t, proto.GetSupplier())
	require.Empty(t, proto.GetSupplier().GetPid())
	require.Empty(t, proto.GetSupplier().GetBin())
	require.Empty(t, proto.GetSupplier().GetName())
	require.Empty(t, proto.GetSupplier().GetFullName())
}
