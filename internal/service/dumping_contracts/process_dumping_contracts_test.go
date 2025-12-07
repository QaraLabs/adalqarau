package dumping_contracts_test

import (
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
	"github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
	"github.com/DACA-Project/daca-api/internal/service/dumping_contracts/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_ProcessDumpingContracts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prepare func(mc *minimock.Controller) *mocks.RepositoryMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful process dumping contracts",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessDumpingContractsMock.Expect(t.Context(), 10.0).Return(nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "repository error",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.ProcessDumpingContractsMock.Expect(t.Context(), 10.0).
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
			configRepo := mocks.NewConfigRepositoryMock(mc)
			configRepo.GetBusinessConfigMock.Return(serviceconfig.BusinessConfig{
				DumpingPercentageThreshold: 10.0,
			}, nil)
			service := dumping_contracts.NewDumpingContractsService(
				repo,
				custRepo,
				configRepo,
				telegramService,
			)

			err := service.ProcessDumpingContracts(t.Context())

			tt.wantErr(t, err)
		})
	}
}
