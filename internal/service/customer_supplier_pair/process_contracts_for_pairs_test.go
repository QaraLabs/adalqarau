package service_test

import (
	"errors"
	"testing"

	custsupp "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	"github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_ProcessContractsForPairs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prepare func(mc *minimock.Controller) *mocks.RepositoryMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful process contracts for pairs",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractsForPairsMock.Expect(t.Context()).Return(nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessContractsForPairsMock.Expect(t.Context()).
					Return(errors.New("database error"))
				return repo
			},
			wantErr: assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)
			service := custsupp.NewCustomerSupplierPairService(repo, custRepo, telegramService)

			err := service.ProcessContractsForPairs(t.Context())

			tt.wantErr(t, err)
		})
	}
}
