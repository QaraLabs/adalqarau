package analysis_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"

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

	var pair analysis.CustomerSupplierPair
	err := json.Unmarshal([]byte(jsonData), &pair)
	require.NoError(t, err)

	reason := "High dependency ratio detected"
	expected := analysis.CustomerSupplierPair{
		ID:                 123,
		CustomerBIN:        "123456789123",
		SupplierBIN:        "987654321987",
		Count:              15,
		CustomerPercentage: 75.5,
		SupplierPercentage: 80.2,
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
		Status: common.InProgress,
		Reason: &reason,
		Hidden: false,
	}

	assert.Equal(t, expected, pair)
}

func TestCustomerSupplierPair_JSONMarshal(t *testing.T) {
	t.Parallel()

	reason := "Test reason"
	pair := analysis.CustomerSupplierPair{
		ID:                 123,
		CustomerBIN:        "123456789123",
		SupplierBIN:        "987654321987",
		Count:              15,
		CustomerPercentage: 75.5,
		SupplierPercentage: 80.2,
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
		Status: common.InProgress,
		Reason: &reason,
		Hidden: false,
	}

	jsonData, err := json.Marshal(pair)
	require.NoError(t, err)

	var unmarshaled analysis.CustomerSupplierPair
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

	var pair analysis.CustomerSupplierPair
	err := json.Unmarshal([]byte(jsonData), &pair)
	require.NoError(t, err)

	expected := analysis.CustomerSupplierPair{
		ID:                 123,
		CustomerBIN:        "123456789123",
		SupplierBIN:        "987654321987",
		Count:              15,
		CustomerPercentage: 75.5,
		SupplierPercentage: 80.2,
		Customer:           company.Company{PID: 1},
		Supplier:           company.Company{PID: 2},
		Status:             common.Done,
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

	var pair analysis.CustomerSupplierPair
	err := json.Unmarshal([]byte(jsonData), &pair)
	require.NoError(t, err)

	expected := analysis.CustomerSupplierPair{
		ID:                 0,
		CustomerBIN:        "",
		SupplierBIN:        "",
		Count:              0,
		CustomerPercentage: 0.0,
		SupplierPercentage: 0.0,
		Customer:           company.Company{},
		Supplier:           company.Company{},
		Status:             common.IndicatorStatus(0),
		Hidden:             false,
	}

	assert.Equal(t, expected, pair)
}

func TestCustomerSupplierPair_ToProto(t *testing.T) {
	t.Parallel()

	pair := analysis.CustomerSupplierPair{
		ID:                 123,
		CustomerBIN:        "123456789123",
		SupplierBIN:        "987654321987",
		Count:              15,
		CustomerPercentage: 75.5,
		SupplierPercentage: 80.2,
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
	}

	proto := pair.ToProto()

	assert.Equal(t, int64(123), proto.GetId())
	assert.Equal(t, "123456789123", proto.GetCustomerBin())
	assert.Equal(t, "987654321987", proto.GetSupplierBin())
	assert.Equal(t, int32(15), proto.GetCount())
	assert.InDelta(t, 75.5, proto.GetCustomerPercentage(), 0.001)
	assert.InDelta(t, 80.2, proto.GetSupplierPercentage(), 0.001)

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

func TestCustomerSupplierPair_ToProto_EmptyFields(t *testing.T) {
	t.Parallel()

	pair := analysis.CustomerSupplierPair{}

	proto := pair.ToProto()

	require.Empty(t, proto.GetId())
	require.Empty(t, proto.GetCustomerBin())
	require.Empty(t, proto.GetSupplierBin())
	require.Empty(t, proto.GetCount())
	require.Empty(t, proto.GetCustomerPercentage())
	require.Empty(t, proto.GetSupplierPercentage())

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
