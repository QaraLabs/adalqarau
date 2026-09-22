package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	partnershiprepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/partnership_intensity"
	custsupp "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type noopDB struct{}

func (noopDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("unexpected Exec call")
}

func (noopDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query call")
}

func (noopDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return noopRow{err: errors.New("unexpected QueryRow call")}
}

type noopRow struct{ err error }

func (r noopRow) Scan(...any) error { return r.err }

func TestService_EnrichCustomerSupplierPairs(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)

	pairs := []analysis.CustomerSupplierPair{
		{
			ID:                 1,
			SupplierBIN:        "123456789012",
			CustomerBIN:        "987654321098",
			SupplierPercentage: 0.5,
			CustomerPercentage: 0.25,
		},
	}
	custRepo.GetCompaniesByBINsMock.When(t.Context(), []string{"123456789012", "987654321098"}).
		Then(map[string]*company.Company{
			"123456789012": {BIN: "123456789012", NameRu: "Supplier Inc"},
			"987654321098": {BIN: "987654321098", NameRu: "Customer Corp"},
		}, nil)

	service := custsupp.NewCustomerSupplierPairService(
		partnershiprepo.NewRepository(db.New(noopDB{})),
		custRepo,
		nil,

		nil)

	got, err := service.EnrichCustomerSupplierPairs(t.Context(), pairs)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Supplier Inc", got[0].Supplier.NameRu)
	assert.Equal(t, "Customer Corp", got[0].Customer.NameRu)
	assert.Equal(t, 50.0, got[0].SupplierPercentage)
	assert.Equal(t, 25.0, got[0].CustomerPercentage)
}

func TestService_EnrichCustomerSupplierPairs_NoRepository(t *testing.T) {
	t.Parallel()

	service := custsupp.NewCustomerSupplierPairService(partnershiprepo.NewRepository(db.New(noopDB{})), nil, nil, nil)
	pairs := []analysis.CustomerSupplierPair{{SupplierBIN: "123"}}

	got, err := service.EnrichCustomerSupplierPairs(t.Context(), pairs)

	require.NoError(t, err)
	assert.Equal(t, pairs, got)
}
