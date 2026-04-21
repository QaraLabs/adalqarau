package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	custsupp "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_GetCustomerSupplierPairs(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx    context.Context
		filter export.GetIndicatorFilter
	}

	tests := []struct {
		name      string
		args      args
		prepare   func(mc *minimock.Controller) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock)
		wantPairs []analysis.CustomerSupplierPair
		wantTotal int
		wantErr   assert.ErrorAssertionFunc
	}{
		{
			name: "successful get customer supplier pairs",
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

				pairs := []analysis.CustomerSupplierPair{
					{
						ID:                 1,
						SupplierBIN:        "123456789012",
						CustomerBIN:        "987654321098",
						SupplierPercentage: 0.50,
						CustomerPercentage: 0.50,
					},
				}
				repo.GetCustomerSupplierPairsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:    1,
					Limit:   10,
					Regions: region.Regions{region.Astana},
				}).Return(pairs, nil)
				repo.GetTotalCustomerSupplierPairsCountMock.Expect(t.Context(), export.GetIndicatorFilter{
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
			wantPairs: []analysis.CustomerSupplierPair{
				{
					ID:                 1,
					SupplierBIN:        "123456789012",
					CustomerBIN:        "987654321098",
					SupplierPercentage: 50.0,
					CustomerPercentage: 50.0,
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
			name: "repository error on get pairs",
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
				repo.GetCustomerSupplierPairsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(nil, errors.New("database error"))
				return repo, custRepo
			},
			wantPairs: nil,
			wantTotal: 0,
			wantErr:   assert.Error,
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

				pairs := []analysis.CustomerSupplierPair{
					{SupplierBIN: "123456789012"},
				}
				repo.GetCustomerSupplierPairsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(pairs, nil)

				custRepo.GetCompaniesByBINsMock.When(t.Context(), []string{"123456789012"}).
					Then(nil, errors.New("enrichment error"))

				return repo, custRepo
			},
			wantPairs: nil,
			wantTotal: 0,
			wantErr:   assert.Error,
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

				pairs := []analysis.CustomerSupplierPair{}
				repo.GetCustomerSupplierPairsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return(pairs, nil)

				emptyCompanies := make(map[string]*company.Company)
				custRepo.GetCompaniesByBINsMock.When(t.Context(), []string{}).
					Then(emptyCompanies, nil)

				repo.GetTotalCustomerSupplierPairsCountMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).
					Return(int64(0), errors.New("count error"))

				return repo, custRepo
			},
			wantPairs: nil,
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
				repo.GetCustomerSupplierPairsMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).Return([]analysis.CustomerSupplierPair{}, nil)

				emptyCompanies := make(map[string]*company.Company)
				custRepo.GetCompaniesByBINsMock.When(t.Context(), []string{}).
					Then(emptyCompanies, nil)

				repo.GetTotalCustomerSupplierPairsCountMock.Expect(t.Context(), export.GetIndicatorFilter{
					Page:  1,
					Limit: 10,
				}).
					Return(int64(0), nil)
				return repo, custRepo
			},
			wantPairs: []analysis.CustomerSupplierPair{},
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
			svc := custsupp.NewCustomerSupplierPairService(
				repo,
				custRepo,
				configRepo,
				telegramService,
				nil,
			)

			gotPairs, gotTotal, err := svc.GetCustomerSupplierPairs(tt.args.ctx, tt.args.filter)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantPairs, gotPairs)
			assert.Equal(t, tt.wantTotal, gotTotal)
		})
	}
}
