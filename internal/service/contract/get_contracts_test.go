package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_GetContracts(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx    context.Context
		filter models.GetIndicatorFilter
	}

	tests := []struct {
		name          string
		args          args
		prepare       func(mc *minimock.Controller) *mocks.RepositoryMock
		wantContracts []models.Contract
		wantTotal     int
		wantErr       assert.ErrorAssertionFunc
	}{
		{
			name: "successful get contracts",
			args: args{
				ctx: t.Context(),
				filter: models.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: []int32{1, 2},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				expectedContracts := []models.Contract{
					{
						ID:          1,
						ContractSum: 1000.0,
						RegionID:    1,
						CrDate:      "2023-01-01",
						Supplier: models.Company{
							BIN:    "123456789012",
							NameRu: "Supplier Inc",
						},
						Customer: models.Company{
							BIN:    "987654321098",
							NameRu: "Customer Corp",
						},
					},
				}
				repo.GetContractsMock.Expect(t.Context(), models.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: []int32{1, 2},
				}).Return(expectedContracts, 1, nil)
				return repo
			},
			wantContracts: []models.Contract{
				{
					ID:          1,
					ContractSum: 1000.0,
					RegionID:    1,
					CrDate:      "2023-01-01",
					Supplier: models.Company{
						BIN:    "123456789012",
						NameRu: "Supplier Inc",
					},
					Customer: models.Company{
						BIN:    "987654321098",
						NameRu: "Customer Corp",
					},
				},
			},
			wantTotal: 1,
			wantErr:   assert.NoError,
		},
		{
			name: "repository error",
			args: args{
				ctx: t.Context(),
				filter: models.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetContractsMock.Expect(t.Context(), models.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(nil, 0, errors.New("database error"))
				return repo
			},
			wantContracts: nil,
			wantTotal:     0,
			wantErr:       assert.Error,
		},
		{
			name: "empty result set",
			args: args{
				ctx: t.Context(),
				filter: models.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: []int32{999}, // non-existent region
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetContractsMock.Expect(t.Context(), models.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: []int32{999},
				}).Return([]models.Contract{}, 0, nil)
				return repo
			},
			wantContracts: []models.Contract{},
			wantTotal:     0,
			wantErr:       assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			service := contract.NewContractService(repo)

			gotContracts, gotTotal, err := service.GetContracts(tt.args.ctx, tt.args.filter)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantContracts, gotContracts)
			assert.Equal(t, tt.wantTotal, gotTotal)
		})
	}
}

func TestService_GetContractPayments(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
	}

	tests := []struct {
		name         string
		args         args
		prepare      func(mc *minimock.Controller) *mocks.RepositoryMock
		wantPayments []models.ContractPayment
		wantTotal    int
		wantErr      assert.ErrorAssertionFunc
	}{
		{
			name: "successful get contract payments",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				expectedPayments := []models.ContractPayment{
					{
						ContractID: 123,
						PaySum:     1000.0,
						PayDate:    "2023-01-01",
					},
					{
						ContractID: 124,
						PaySum:     2000.0,
						PayDate:    "2023-01-02",
					},
				}
				repo.GetContractPaymentsMock.Expect(t.Context()).
					Return(expectedPayments, 2, nil)
				return repo
			},
			wantPayments: []models.ContractPayment{
				{
					ContractID: 123,
					PaySum:     1000.0,
					PayDate:    "2023-01-01",
				},
				{
					ContractID: 124,
					PaySum:     2000.0,
					PayDate:    "2023-01-02",
				},
			},
			wantTotal: 2,
			wantErr:   assert.NoError,
		},
		{
			name: "repository error",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetContractPaymentsMock.Expect(t.Context()).
					Return(nil, 0, errors.New("database error"))
				return repo
			},
			wantPayments: nil,
			wantTotal:    0,
			wantErr:      assert.Error,
		},
		{
			name: "empty payments result",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetContractPaymentsMock.Expect(t.Context()).
					Return([]models.ContractPayment{}, 0, nil)
				return repo
			},
			wantPayments: []models.ContractPayment{},
			wantTotal:    0,
			wantErr:      assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			service := contract.NewContractService(repo)

			gotPayments, gotTotal, err := service.GetContractPayments(tt.args.ctx)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantPayments, gotPayments)
			assert.Equal(t, tt.wantTotal, gotTotal)
		})
	}
}
