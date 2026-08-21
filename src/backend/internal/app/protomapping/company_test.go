package protomapping

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/stretchr/testify/assert"
)

func TestCompanyMappings(t *testing.T) {
	t.Parallel()

	value := company.Company{
		PID:        123,
		BIN:        "123456789012",
		NameRu:     "Компания",
		FullNameRu: "Полное название",
		NameKk:     "Компания КК",
		FullNameKk: "Толық атауы",
	}

	customer := ToProtoCustomer(value)
	supplier := ToProtoSupplier(value)

	assert.Equal(t, value.PID, customer.GetPid())
	assert.Equal(t, value.BIN, customer.GetBin())
	assert.Equal(t, value.NameRu, customer.GetName())
	assert.Equal(t, value.FullNameRu, customer.GetFullName())
	assert.Equal(t, value.NameKk, customer.GetNameKk())
	assert.Equal(t, value.FullNameKk, customer.GetFullNameKk())
	assert.Equal(t, value.PID, supplier.GetPid())
	assert.Equal(t, value.BIN, supplier.GetBin())
	assert.Equal(t, value.NameRu, supplier.GetName())
	assert.Equal(t, value.FullNameRu, supplier.GetFullName())
	assert.Equal(t, value.NameKk, supplier.GetNameKk())
	assert.Equal(t, value.FullNameKk, supplier.GetFullNameKk())
}
