package analysis_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"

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

	var contract analysis.ProblematicContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	require.NoError(t, err)

	reason := "Payment delay detected"
	expected := analysis.ProblematicContract{
		ID:                123,
		ContractNumberSys: "SYS-2023-12345",
		CrDate:            "2023-06-15",
		PayDate:           "2023-07-15",
		ActTypes:          []string{"Type A", "Type B", "Type C"},
		PaySum:            750000.50,
		CustomerBIN:       "123456789123",
		SupplierBIN:       "987654321987",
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
		RegionID:      10,
		Year:          2023,
		FaktTradeName: "Construction Services",
		Status:        common.InProgress,
		Reason:        &reason,
	}

	assert.Equal(t, expected, contract)
}

func TestProblematicContract_JSONMarshal(t *testing.T) {
	t.Parallel()

	reason := "Test reason"
	contract := analysis.ProblematicContract{
		ID:                123,
		ContractNumberSys: "SYS-2023-12345",
		CrDate:            "2023-06-15",
		PayDate:           "2023-07-15",
		ActTypes:          []string{"Type A", "Type B", "Type C"},
		PaySum:            750000.50,
		CustomerBIN:       "123456789123",
		SupplierBIN:       "987654321987",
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
		RegionID:      10,
		Year:          2023,
		FaktTradeName: "Construction Services",
		Status:        common.InProgress,
		Reason:        &reason,
	}

	jsonData, err := json.Marshal(contract)
	require.NoError(t, err)

	var unmarshaled analysis.ProblematicContract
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

	var contract analysis.ProblematicContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	require.NoError(t, err)

	expected := analysis.ProblematicContract{
		ID:                123,
		ContractNumberSys: "SYS-2023-12345",
		CrDate:            "2023-06-15",
		PayDate:           "2023-07-15",
		ActTypes:          []string{},
		PaySum:            750000.50,
		CustomerBIN:       "123456789123",
		SupplierBIN:       "987654321987",
		Customer:          company.Company{PID: 1},
		Supplier:          company.Company{PID: 2},
		RegionID:          10,
		Year:              2023,
		FaktTradeName:     "Construction Services",
		Status:            common.Done,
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

	var contract analysis.ProblematicContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	require.NoError(t, err)

	expected := analysis.ProblematicContract{
		ID:                123,
		ContractNumberSys: "SYS-2023-12345",
		CrDate:            "2023-06-15",
		PayDate:           "2023-07-15",
		ActTypes:          nil,
		PaySum:            750000.50,
		CustomerBIN:       "123456789123",
		SupplierBIN:       "987654321987",
		Customer:          company.Company{PID: 1},
		Supplier:          company.Company{PID: 2},
		RegionID:          10,
		Year:              2023,
		FaktTradeName:     "Construction Services",
		Status:            common.Done,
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

	var contract analysis.ProblematicContract
	err := json.Unmarshal([]byte(jsonData), &contract)
	require.NoError(t, err)

	expected := analysis.ProblematicContract{
		ID:                0,
		ContractNumberSys: "",
		CrDate:            "",
		PayDate:           "",
		ActTypes:          []string{},
		PaySum:            0.0,
		CustomerBIN:       "",
		SupplierBIN:       "",
		Customer:          company.Company{},
		Supplier:          company.Company{},
		RegionID:          0,
		Year:              0,
		FaktTradeName:     "",
		Status:            common.IndicatorStatus(0),
	}

	assert.Equal(t, expected, contract)
}

func TestProblematicContract_ToProto(t *testing.T) {
	t.Parallel()

	contract := analysis.ProblematicContract{
		ID:                789,
		ContractNumberSys: "PROB-2023-789",
		CrDate:            "2023-08-01",
		PayDate:           "2023-09-01",
		ActTypes:          []string{"Type X", "Type Y"},
		PaySum:            50000.25,
		CustomerBIN:       "333333333333",
		SupplierBIN:       "444444444444",
		Customer: company.Company{
			PID:        30,
			BIN:        "333333333333",
			NameRu:     "Problem Customer",
			FullNameRu: "Problem Customer Full",
		},
		Supplier: company.Company{
			PID:        40,
			BIN:        "444444444444",
			NameRu:     "Problem Supplier",
			FullNameRu: "Problem Supplier Full",
		},
		RegionID:      15,
		FaktTradeName: "Problem Trade",
	}

	proto := contract.ToProto()

	assert.Equal(t, int64(789), proto.GetId())
	assert.Equal(t, "PROB-2023-789", proto.GetContractNumberSys())
	assert.Equal(t, "2023-08-01", proto.GetCrdate())
	assert.Equal(t, "2023-09-01", proto.GetPayDate())
	assert.Equal(t, []string{"Type X", "Type Y"}, proto.GetActTypes())
	assert.InDelta(t, 50000.25, proto.GetPaySum(), 0.001)
	assert.Equal(t, int32(15), proto.GetRegionId())
	assert.Equal(t, "Problem Trade", proto.GetFaktTradeMethod())

	// Test Customer proto
	assert.NotNil(t, proto.GetCustomer())
	assert.Equal(t, int64(30), proto.GetCustomer().GetPid())
	assert.Equal(t, "333333333333", proto.GetCustomer().GetBin())
	assert.Equal(t, "Problem Customer", proto.GetCustomer().GetName())
	assert.Equal(t, "Problem Customer Full", proto.GetCustomer().GetFullName())

	// Test Supplier proto
	assert.NotNil(t, proto.GetSupplier())
	assert.Equal(t, int64(40), proto.GetSupplier().GetPid())
	assert.Equal(t, "444444444444", proto.GetSupplier().GetBin())
	assert.Equal(t, "Problem Supplier", proto.GetSupplier().GetName())
	assert.Equal(t, "Problem Supplier Full", proto.GetSupplier().GetFullName())
}

func TestProblematicContract_ToProto_EmptyFields(t *testing.T) {
	t.Parallel()

	contract := analysis.ProblematicContract{}

	proto := contract.ToProto()

	assert.Equal(t, int64(0), proto.GetId())
	require.Empty(t, proto.GetContractNumberSys())
	require.Empty(t, proto.GetCrdate())
	require.Empty(t, proto.GetPayDate())
	require.Empty(t, proto.GetActTypes())
	require.Empty(t, proto.GetPaySum())
	require.Empty(t, proto.GetRegionId())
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
