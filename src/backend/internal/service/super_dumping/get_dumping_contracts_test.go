package super_dumping_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	dumping_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_GetDumpingContracts(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx    context.Context
		filter export.GetIndicatorFilter
	}

	tests := []struct {
		name          string
		args          args
		prepare       func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock)
		wantContracts []analysis.DumpingContract
		wantTotal     int
		wantErr       assert.ErrorAssertionFunc
	}{
		{
			name: "successful get dumping contracts",
			args: args{
				ctx: t.Context(),
				filter: export.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: region.Regions{region.Astana},
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)

				contracts := []analysis.DumpingContract{
					{
						DumpingContractBase: analysis.DumpingContractBase{
							ID:          1,
							SupplierBIN: "123456789012",
							CustomerBIN: "987654321098",
						},
					},
				}
				repo.GetDumpingContractsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: region.Regions{region.Astana},
				}).Return(contracts, nil)
				repo.GetTotalDumpingContractsCountMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: region.Regions{region.Astana},
				}).
					Return(int64(1), nil)

				suppliers := map[string]*company.Company{
					"123456789012": {BIN: "123456789012", NameRu: "Supplier Inc"},
				}
				customers := map[string]*company.Company{
					"987654321098": {BIN: "987654321098", NameRu: "Customer Corp"},
				}
				custRepo.GetCompaniesByBINsMock.When(t.Context(), []string{"123456789012"}).
					Then(suppliers, nil)
				custRepo.GetCompaniesByBINsMock.When(t.Context(), []string{"987654321098"}).
					Then(customers, nil)

				return repo, custRepo
			},
			wantContracts: []analysis.DumpingContract{
				{
					DumpingContractBase: analysis.DumpingContractBase{
						ID:          1,
						SupplierBIN: "123456789012",
						CustomerBIN: "987654321098",
						Supplier:    company.Company{BIN: "123456789012", NameRu: "Supplier Inc"},
						Customer:    company.Company{BIN: "987654321098", NameRu: "Customer Corp"},
					},
				},
			},
			wantTotal: 1,
			wantErr:   assert.NoError,
		},
		{
			name: "repository error on get contracts",
			args: args{
				ctx: t.Context(),
				filter: export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
				repo.GetDumpingContractsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(nil, errors.New("database error"))
				return repo, custRepo
			},
			wantContracts: nil,
			wantTotal:     0,
			wantErr:       assert.Error,
		},
		{
			name: "enrichment error",
			args: args{
				ctx: t.Context(),
				filter: export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)

				contracts := []analysis.DumpingContract{
					{
						DumpingContractBase: analysis.DumpingContractBase{
							SupplierBIN: "123456789012",
						},
					},
				}
				repo.GetDumpingContractsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(contracts, nil)

				custRepo.GetCompaniesByBINsMock.When(t.Context(), []string{"123456789012"}).
					Then(nil, errors.New("enrichment error"))

				return repo, custRepo
			},
			wantContracts: nil,
			wantTotal:     0,
			wantErr:       assert.Error,
		},
		{
			name: "error getting total count",
			args: args{
				ctx: t.Context(),
				filter: export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)

				contracts := []analysis.DumpingContract{}
				repo.GetDumpingContractsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(contracts, nil)
				repo.GetTotalDumpingContractsCountMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).
					Return(int64(0), errors.New("count error"))

				return repo, custRepo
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
					Page:  1,
					Limit: 10,
				},
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock) {
				repo := mocks.NewRepositoryMock(mc)
				custRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
				repo.GetDumpingContractsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return([]analysis.DumpingContract{}, nil)
				repo.GetTotalDumpingContractsCountMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).
					Return(int64(0), nil)
				return repo, custRepo
			},
			wantContracts: []analysis.DumpingContract{},
			wantTotal:     0,
			wantErr:       assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo, custRepo := tt.prepare(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)
			configRepo := mocks.NewConfigRepositoryMock(mc)
			configRepo.GetBusinessConfigMock.Optional().Return(serviceconfig.BusinessConfig{
				DumpingPercentageThreshold: 10.0,
			}, nil)
			service := dumping_contracts.NewDumpingContractsService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			gotContracts, gotTotal, err := service.GetDumpingContracts(tt.args.ctx, tt.args.filter)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantContracts, gotContracts)
			assert.Equal(t, tt.wantTotal, gotTotal)
		})
	}
}

func TestService_GetAvailableYears(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		prepare   func(mc *minimock.Controller) *mocks.RepositoryMock
		wantYears []int32
		wantErr   assert.ErrorAssertionFunc
	}{
		{
			name: "successful get available years",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAvailableYearsMock.Expect(t.Context()).
					Return([]int32{2021, 2022, 2023}, nil)
				return repo
			},
			wantYears: []int32{2021, 2022, 2023},
			wantErr:   assert.NoError,
		},
		{
			name: "repository error",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAvailableYearsMock.Expect(t.Context()).
					Return(nil, errors.New("database error"))
				return repo
			},
			wantYears: nil,
			wantErr:   assert.Error,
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
			configRepo.GetBusinessConfigMock.Optional().Return(serviceconfig.BusinessConfig{
				DumpingPercentageThreshold: 10.0,
			}, nil)
			service := dumping_contracts.NewDumpingContractsService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			gotYears, err := service.GetAvailableYears(t.Context())

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantYears, gotYears)
		})
	}
}

func TestService_GetAvailableFaktTradeMethods(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		prepare     func(mc *minimock.Controller) *mocks.RepositoryMock
		wantMethods []string
		wantErr     assert.ErrorAssertionFunc
	}{
		{
			name: "successful get available fakt trade methods",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAvailableFaktTradeMethodsMock.Expect(t.Context()).
					Return([]string{"Method1", "Method2"}, nil)
				return repo
			},
			wantMethods: []string{"Method1", "Method2"},
			wantErr:     assert.NoError,
		},
		{
			name: "repository error",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetAvailableFaktTradeMethodsMock.Expect(t.Context()).
					Return(nil, errors.New("database error"))
				return repo
			},
			wantMethods: nil,
			wantErr:     assert.Error,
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
			configRepo.GetBusinessConfigMock.Optional().Return(serviceconfig.BusinessConfig{
				DumpingPercentageThreshold: 10.0,
			}, nil)
			service := dumping_contracts.NewDumpingContractsService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			gotMethods, err := service.GetAvailableFaktTradeMethods(t.Context())

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantMethods, gotMethods)
		})
	}
}
