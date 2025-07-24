package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompany_JSONUnmarshal(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	expected := models.Company{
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

	assert.Equal(t, expected, company)
}

func TestCompany_JSONMarshal(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	var unmarshaled models.Company
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, company, unmarshaled)
}

func TestCompany_EmptyFields(t *testing.T) {
	t.Parallel()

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
	require.NoError(t, err)

	expected := models.Company{
		PID:         0,
		BIN:         "",
		IIN:         "",
		NameRu:      "",
		Email:       "",
		CountryCode: "",
		Year:        0,
	}

	assert.Equal(t, expected, company)
}

func TestCompany_ToProtoCustomer(t *testing.T) {
	t.Parallel()

	company := models.Company{
		PID:        12345,
		BIN:        "123456789123",
		NameRu:     "Test Company",
		FullNameRu: "Test Company Full Name",
	}

	customer := company.ToProtoCustomer()

	assert.Equal(t, int64(12345), customer.GetPid())
	assert.Equal(t, "123456789123", customer.GetBin())
	assert.Equal(t, "Test Company", customer.GetName())
	assert.Equal(t, "Test Company Full Name", customer.GetFullName())
}

func TestCompany_ToProtoSupplier(t *testing.T) {
	t.Parallel()

	company := models.Company{
		PID:        67890,
		BIN:        "987654321987",
		NameRu:     "Supplier Company",
		FullNameRu: "Supplier Company Full Name",
	}

	supplier := company.ToProtoSupplier()

	assert.Equal(t, int64(67890), supplier.GetPid())
	assert.Equal(t, "987654321987", supplier.GetBin())
	assert.Equal(t, "Supplier Company", supplier.GetName())
	assert.Equal(t, "Supplier Company Full Name", supplier.GetFullName())
}

func TestCompany_ToProtoCustomer_EmptyFields(t *testing.T) {
	t.Parallel()

	company := models.Company{}

	customer := company.ToProtoCustomer()

	require.Empty(t, customer.GetPid())
	require.Empty(t, customer.GetBin())
	require.Empty(t, customer.GetName())
	require.Empty(t, customer.GetFullName())
}

func TestCompany_ToProtoSupplier_EmptyFields(t *testing.T) {
	t.Parallel()

	company := models.Company{}

	supplier := company.ToProtoSupplier()

	require.Empty(t, supplier.GetPid())
	require.Empty(t, supplier.GetBin())
	require.Empty(t, supplier.GetName())
	require.Empty(t, supplier.GetFullName())
}
