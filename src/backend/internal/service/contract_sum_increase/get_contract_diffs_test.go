package contract_sum_increase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func newTestService(mc *minimock.Controller, repo *mocks.RepositoryMock) *contract_diff.Service {
	return contract_diff.NewContractDiffService(repo, mocks.NewCustomerSupplierRepositoryMock(mc),
		mocks.NewConfigRepositoryMock(mc), mocks.NewTelegramServiceMock(mc), nil)
}

func TestService_GetContractDiffs(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx    context.Context
		filter export.GetIndicatorFilter
	}

	tests := []struct {
		name      string
		args      args
		prepare   func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock)
		wantDiffs []analysis.ContractDiff
		wantTotal int
		wantErr   assert.ErrorAssertionFunc
	}{
		{
			name: "successful get contract diffs",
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

				diffs := []analysis.ContractDiff{
					{
						ID:                     1,
						SupplierBIN:            "123456789012",
						CustomerBIN:            "987654321098",
						ContractSumDiffPercent: lo.ToPtr(10000.0),
					},
				}
				repo.GetContractDiffsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: region.Regions{region.Astana},
				}).Return(diffs, nil)
				repo.GetTotalContractDiffsCountMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: region.Regions{region.Astana},
				}).Return(int64(1), nil)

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
			wantDiffs: []analysis.ContractDiff{
				{
					ID:                     1,
					SupplierBIN:            "123456789012",
					CustomerBIN:            "987654321098",
					ContractSumDiffPercent: lo.ToPtr(10000.0),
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
			name: "repository error on get contract diffs",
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
				repo.GetContractDiffsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(nil, errors.New("database error"))
				return repo, custRepo
			},
			wantDiffs: nil,
			wantTotal: 0,
			wantErr:   assert.Error,
		},
		{
			name: "repository error on get total count",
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
				repo.GetContractDiffsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return([]analysis.ContractDiff{}, nil)
				repo.GetTotalContractDiffsCountMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(int64(0), errors.New("database error"))
				return repo, custRepo
			},
			wantDiffs: nil,
			wantTotal: 0,
			wantErr:   assert.Error,
		},
		{
			name: "error enriching contract diffs",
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

				diffs := []analysis.ContractDiff{
					{SupplierBIN: "123456789012"},
				}
				repo.GetContractDiffsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(diffs, nil)
				repo.GetTotalContractDiffsCountMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(int64(1), nil)

				custRepo.GetCompaniesByBINsMock.When(t.Context(), []string{"123456789012"}).
					Then(nil, errors.New("enrichment error"))

				return repo, custRepo
			},
			wantDiffs: nil,
			wantTotal: 0,
			wantErr:   assert.Error,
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
				repo.GetContractDiffsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return([]analysis.ContractDiff{}, nil)
				repo.GetTotalContractDiffsCountMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(int64(0), nil)
				return repo, custRepo
			},
			wantDiffs: []analysis.ContractDiff{},
			wantTotal: 0,
			wantErr:   assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo, custRepo := tt.prepare(mc)
			configRepo := mocks.NewConfigRepositoryMock(mc)
			telegramService := mocks.NewTelegramServiceMock(mc)
			service := contract_diff.NewContractDiffService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			gotDiffs, gotTotal, err := service.GetContractDiffs(tt.args.ctx, tt.args.filter)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantDiffs, gotDiffs)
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
				years := []int32{2021, 2022, 2023}
				m := mocks.NewRepositoryMock(mc)
				m.GetAvailableYearsMock.Expect(t.Context()).Return(years, nil)
				return m
			},
			wantYears: []int32{2021, 2022, 2023},
			wantErr:   assert.NoError,
		},
		{
			name: "repository error",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				m := mocks.NewRepositoryMock(mc)
				m.GetAvailableYearsMock.Expect(t.Context()).
					Return(nil, errors.New("database error"))
				return m
			},
			wantYears: nil,
			wantErr:   assert.Error,
		},
		{
			name: "empty years",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				m := mocks.NewRepositoryMock(mc)
				m.GetAvailableYearsMock.Expect(t.Context()).Return([]int32{}, nil)
				return m
			},
			wantYears: []int32{},
			wantErr:   assert.NoError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mc := minimock.NewController(t)
			svc := newTestService(mc, tc.prepare(mc))
			years, err := svc.GetAvailableYears(t.Context())
			tc.wantErr(t, err)
			assert.Equal(t, tc.wantYears, years)
		})
	}
}

func TestService_GetAvailableFaktTradeMethods(t *testing.T) {
	t.Parallel()

	methodsList := []string{"Method1", "Method2", "Method3"}
	tests := []struct {
		name        string
		prepare     func(mc *minimock.Controller) *mocks.RepositoryMock
		wantMethods []string
		wantErr     assert.ErrorAssertionFunc
	}{
		{
			name: "successful get available fakt trade methods",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				m := mocks.NewRepositoryMock(mc)
				m.GetAvailableFaktTradeMethodsMock.Expect(t.Context()).Return(methodsList, nil)
				return m
			},
			wantMethods: methodsList,
			wantErr:     assert.NoError,
		},
		{
			name: "repository error",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				m := mocks.NewRepositoryMock(mc)
				m.GetAvailableFaktTradeMethodsMock.Expect(t.Context()).
					Return(nil, errors.New("database error"))
				return m
			},
			wantMethods: nil,
			wantErr:     assert.Error,
		},
		{
			name: "empty methods",
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				m := mocks.NewRepositoryMock(mc)
				m.GetAvailableFaktTradeMethodsMock.Expect(t.Context()).Return([]string{}, nil)
				return m
			},
			wantMethods: []string{},
			wantErr:     assert.NoError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			mc := minimock.NewController(t)
			svc := newTestService(mc, test.prepare(mc))
			methods, err := svc.GetAvailableFaktTradeMethods(t.Context())
			test.wantErr(t, err)
			assert.Equal(t, test.wantMethods, methods)
		})
	}
}
