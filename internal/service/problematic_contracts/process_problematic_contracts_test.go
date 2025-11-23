package problematic_contracts_test

import (
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	probcontracts "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/DACA-Project/daca-api/internal/service/problematic_contracts/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_ProcessProblematicContracts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prepare func(mc *minimock.Controller) *mocks.RepositoryMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful process problematic contracts",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				contracts := []analysis.ProblematicContract{
					{ID: 1},
					{ID: 2},
				}
				repo.FetchContractsMock.Expect(t.Context()).Return(contracts, nil)
				// Use When/Then pattern for flexible matching
				repo.ProcessProblematicContractsMock.When(t.Context(), contracts[0]).Then(nil)
				repo.ProcessProblematicContractsMock.When(t.Context(), contracts[1]).Then(nil)
				return repo
			},
			wantErr: assert.NoError,
		},
		{
			name: "fetch contracts error",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.FetchContractsMock.Expect(t.Context()).Return(nil, errors.New("fetch error"))
				return repo
			},
			wantErr: assert.Error,
		},
		{
			name: "process contract error",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				contracts := []analysis.ProblematicContract{
					{ID: 1},
				}
				repo.FetchContractsMock.Expect(t.Context()).Return(contracts, nil)
				repo.ProcessProblematicContractsMock.When(t.Context(), contracts[0]).
					Then(errors.New("process error"))
				return repo
			},
			wantErr: assert.Error,
		},
		{
			name: "empty contracts list",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.FetchContractsMock.Expect(t.Context()).
					Return([]analysis.ProblematicContract{}, nil)
				return repo
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)
			service := probcontracts.NewProblematicContractService(repo, custRepo, telegramService)

			err := service.ProcessProblematicContracts(t.Context())

			tt.wantErr(t, err)
		})
	}
}
