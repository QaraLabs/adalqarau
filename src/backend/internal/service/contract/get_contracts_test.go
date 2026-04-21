package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"

	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_GetContracts(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx    context.Context
		filter export.GetIndicatorFilter
	}

	tests := []struct {
		name          string
		args          args
		prepare       func(mc *minimock.Controller) *mocks.RepositoryMock
		wantContracts []contractmodel.Contract
		wantTotal     int
		wantErr       assert.ErrorAssertionFunc
	}{
		{
			name: "successful get contracts",
			args: args{
				ctx: t.Context(),
				filter: export.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: region.Regions{region.Astana, region.Almaty},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				expectedContracts := []contractmodel.Contract{
					{
						ID:          1,
						ContractSum: 1000.0,
						RegionID:    1,
						CrDate:      "2023-01-01",
						Supplier: company.Company{
							BIN:    "123456789012",
							NameRu: "Supplier Inc",
						},
						Customer: company.Company{
							BIN:    "987654321098",
							NameRu: "Customer Corp",
						},
					},
				}
				repo.GetContractsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: region.Regions{region.Astana, region.Almaty},
				}).Return(expectedContracts, 1, nil)
				return repo
			},
			wantContracts: []contractmodel.Contract{
				{
					ID:          1,
					ContractSum: 1000.0,
					RegionID:    1,
					CrDate:      "2023-01-01",
					Supplier: company.Company{
						BIN:    "123456789012",
						NameRu: "Supplier Inc",
					},
					Customer: company.Company{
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
				filter: export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetContractsMock.Expect(t.Context(), export.GetIndicatorFilter{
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
				filter: export.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: region.Regions{999}, // non-existent region
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetContractsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: region.Regions{999}, // non-existent region
				}).Return([]contractmodel.Contract{}, 0, nil)
				return repo
			},
			wantContracts: []contractmodel.Contract{},
			wantTotal:     0,
			wantErr:       assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			configRepo := mocks.NewConfigRepositoryMock(mc)
			service := contract.NewContractService(repo, configRepo)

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
		wantPayments []contractmodel.Payment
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
				expectedPayments := []contractmodel.Payment{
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
			wantPayments: []contractmodel.Payment{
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
					Return([]contractmodel.Payment{}, 0, nil)
				return repo
			},
			wantPayments: []contractmodel.Payment{},
			wantTotal:    0,
			wantErr:      assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			configRepo := mocks.NewConfigRepositoryMock(mc)
			service := contract.NewContractService(repo, configRepo)

			gotPayments, gotTotal, err := service.GetContractPayments(tt.args.ctx)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantPayments, gotPayments)
			assert.Equal(t, tt.wantTotal, gotTotal)
		})
	}
}
