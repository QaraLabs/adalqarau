package company_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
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
		"email": "test@c.com",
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

	var c company.Company
	err := json.Unmarshal([]byte(jsonData), &c)
	require.NoError(t, err)

	expected := company.Company{
		PID:                 12345,
		BIN:                 "123456789123",
		IIN:                 "123456789012",
		INN:                 "123456789",
		UNP:                 "123456789",
		NameRu:              "Test Company",
		FullNameRu:          "Test Company Full Name",
		Email:               "test@c.com",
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

	assert.Equal(t, expected, c)
}

func TestCompany_JSONMarshal(t *testing.T) {
	t.Parallel()

	c := company.Company{
		PID:                 12345,
		BIN:                 "123456789123",
		IIN:                 "123456789012",
		INN:                 "123456789",
		UNP:                 "123456789",
		NameRu:              "Test Company",
		FullNameRu:          "Test Company Full Name",
		Email:               "test@c.com",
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

	jsonData, err := json.Marshal(c)
	require.NoError(t, err)

	var unmarshalled company.Company
	err = json.Unmarshal(jsonData, &unmarshalled)
	require.NoError(t, err)

	assert.Equal(t, c, unmarshalled)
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

	var c company.Company
	err := json.Unmarshal([]byte(jsonData), &c)
	require.NoError(t, err)

	expected := company.Company{
		PID:         0,
		BIN:         "",
		IIN:         "",
		NameRu:      "",
		Email:       "",
		CountryCode: "",
		Year:        0,
	}

	assert.Equal(t, expected, c)
}
