package minimal_dumping_test

import (
	"context"
	"errors"
	"testing"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"

	minimal_dumping_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMinimalDumpingContractsService(t *testing.T) {
	t.Parallel()
	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(mc)
	customerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
	telegramService := mocks.NewTelegramServiceMock(mc)
	configRepo := mocks.NewConfigRepositoryMock(mc)
	configRepo.GetBusinessConfigMock.Optional().Return(serviceconfig.BusinessConfig{
		MinimalDumpingPercentageThreshold: 0.5,
	}, nil)

	service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
		repo,
		customerSupplierRepo,
		configRepo,
		telegramService,
		nil,
	)

	require.NotNil(t, service)
}

func TestService_GetMinimalDumpingContracts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name              string
		filter            export.GetIndicatorFilter
		expectedContracts []analysis.MinimalDumpingContract
		expectedCount     int
		wantErr           assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			filter: export.GetIndicatorFilter{
				Limit:  10,
				Offset: 0,
			},
			expectedContracts: []analysis.MinimalDumpingContract{
				{
					DumpingContractBase: analysis.DumpingContractBase{
						ID:          1,
						CustomerBIN: "123456789012",
						SupplierBIN: "987654321098",
					},
				},
				{
					DumpingContractBase: analysis.DumpingContractBase{
						ID:          2,
						CustomerBIN: "111111111111",
						SupplierBIN: "222222222222",
					},
				},
			},
			expectedCount: 2,
			wantErr:       assert.NoError,
		},
		{
			name: "repository error on get contracts",
			filter: export.GetIndicatorFilter{
				Limit:  10,
				Offset: 0,
			},
			expectedContracts: nil,
			expectedCount:     0,
			wantErr: func(t assert.TestingT, err error, _ ...interface{}) bool {
				return assert.Error(t, err) &&
					assert.Contains(t, err.Error(), "get minimal dumping contracts")
			},
		},
		{
			name: "repository error on get count",
			filter: export.GetIndicatorFilter{
				Limit:  10,
				Offset: 0,
			},
			expectedContracts: nil,
			expectedCount:     0,
			wantErr: func(t assert.TestingT, err error, _ ...interface{}) bool {
				return assert.Error(t, err) &&
					assert.Contains(t, err.Error(), "get total count")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			repo, customerSupplierRepo, telegramService, configRepo := prepareGetMinimalDumpingContracts(
				t,
				tt.name,
			)

			service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
				repo,
				customerSupplierRepo,
				configRepo,
				telegramService,
				nil,
			)

			contracts, count, err := service.GetMinimalDumpingContracts(ctx, tt.filter)

			tt.wantErr(t, err)
			assert.Equal(t, tt.expectedContracts, contracts)
			assert.Equal(t, tt.expectedCount, count)
		})
	}
}

func prepare(
	t *testing.T,
) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock, *mocks.TelegramServiceMock, *mocks.ConfigRepositoryMock) {
	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(mc)
	customerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
	telegramService := mocks.NewTelegramServiceMock(mc)
	configRepo := mocks.NewConfigRepositoryMock(mc)
	configRepo.GetBusinessConfigMock.Optional().Return(serviceconfig.BusinessConfig{
		MinimalDumpingPercentageThreshold: 0.5,
	}, nil)

	return repo, customerSupplierRepo, telegramService, configRepo
}

func prepareGetMinimalDumpingContracts(
	t *testing.T,
	testCase string,
) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock, *mocks.TelegramServiceMock, *mocks.ConfigRepositoryMock) {
	repo, customerSupplierRepo, telegramService, configRepo := prepare(t)

	switch testCase {
	case "success":
		emptyCompanies := make(map[string]*company.Company)
		customerSupplierRepo.GetCompaniesByBINsMock.Set(
			func(_ context.Context, _ []string) (map[string]*company.Company, error) {
				return emptyCompanies, nil
			},
		)

		expectedContracts := []analysis.MinimalDumpingContract{
			{
				DumpingContractBase: analysis.DumpingContractBase{
					ID:          1,
					CustomerBIN: "123456789012",
					SupplierBIN: "987654321098",
				},
			},
			{
				DumpingContractBase: analysis.DumpingContractBase{
					ID:          2,
					CustomerBIN: "111111111111",
					SupplierBIN: "222222222222",
				},
			},
		}
		expectedCount := int64(2)

		repo.GetMinimalDumpingContractsMock.Set(
			func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.MinimalDumpingContract, error) {
				return expectedContracts, nil
			},
		)
		repo.GetTotalMinimalDumpingContractsCountMock.Set(
			func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
				return expectedCount, nil
			},
		)
	case "repository error on get contracts":
		repo.GetMinimalDumpingContractsMock.Set(
			func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.MinimalDumpingContract, error) {
				return nil, errors.New("database error")
			},
		)
	case "repository error on get count":
		emptyCompanies := make(map[string]*company.Company)
		customerSupplierRepo.GetCompaniesByBINsMock.Set(
			func(_ context.Context, _ []string) (map[string]*company.Company, error) {
				return emptyCompanies, nil
			},
		)

		expectedContracts := []analysis.MinimalDumpingContract{
			{
				DumpingContractBase: analysis.DumpingContractBase{
					ID:          1,
					CustomerBIN: "123456789012",
					SupplierBIN: "987654321098",
				},
			},
		}

		repo.GetMinimalDumpingContractsMock.Set(
			func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.MinimalDumpingContract, error) {
				return expectedContracts, nil
			},
		)
		repo.GetTotalMinimalDumpingContractsCountMock.Set(
			func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
				return int64(0), errors.New("count error")
			},
		)
	}

	return repo, customerSupplierRepo, telegramService, configRepo
}

func TestService_GetAvailableYears(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		expectedYears []int32
		wantErr       assert.ErrorAssertionFunc
	}{
		{
			name:          "success",
			expectedYears: []int32{2020, 2021, 2022, 2023},
			wantErr:       assert.NoError,
		},
		{
			name:          "repository error",
			expectedYears: nil,
			wantErr: func(t assert.TestingT, err error, _ ...interface{}) bool {
				return assert.Error(t, err) &&
					assert.Contains(t, err.Error(), "get available years")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			repo, customerSupplierRepo, telegramService, configRepo := prepareGetAvailableYears(
				t,
				tt.name,
			)

			service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
				repo,
				customerSupplierRepo,
				configRepo,
				telegramService,
				nil,
			)

			years, err := service.GetAvailableYears(ctx)

			tt.wantErr(t, err)
			assert.Equal(t, tt.expectedYears, years)
		})
	}
}

func prepareGetAvailableYears(
	t *testing.T,
	testCase string,
) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock, *mocks.TelegramServiceMock, *mocks.ConfigRepositoryMock) {
	repo, customerSupplierRepo, telegramService, configRepo := prepare(t)

	switch testCase {
	case "success":
		expectedYears := []int32{2020, 2021, 2022, 2023}
		repo.GetAvailableYearsMock.Set(
			func(_ context.Context) ([]int32, error) {
				return expectedYears, nil
			},
		)
	case "repository error":
		repo.GetAvailableYearsMock.Set(
			func(_ context.Context) ([]int32, error) {
				return nil, errors.New("database error")
			},
		)
	}

	return repo, customerSupplierRepo, telegramService, configRepo
}

func TestService_GetAvailableFaktTradeMethods(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		expectedMethods []string
		wantErr         assert.ErrorAssertionFunc
	}{
		{
			name:            "success",
			expectedMethods: []string{"method1", "method2", "method3"},
			wantErr:         assert.NoError,
		},
		{
			name:            "repository error",
			expectedMethods: nil,
			wantErr: func(t assert.TestingT, err error, _ ...interface{}) bool {
				return assert.Error(t, err) &&
					assert.Contains(t, err.Error(), "get available fakt trade methods")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			repo, customerSupplierRepo, telegramService, configRepo := prepareGetAvailableFaktTradeMethods(
				t,
				tt.name,
			)

			service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
				repo,
				customerSupplierRepo,
				configRepo,
				telegramService,
				nil,
			)

			methods, err := service.GetAvailableFaktTradeMethods(ctx)

			tt.wantErr(t, err)
			assert.Equal(t, tt.expectedMethods, methods)
		})
	}
}

func prepareGetAvailableFaktTradeMethods(
	t *testing.T,
	testCase string,
) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock, *mocks.TelegramServiceMock, *mocks.ConfigRepositoryMock) {
	repo, customerSupplierRepo, telegramService, configRepo := prepare(t)

	switch testCase {
	case "success":
		expectedMethods := []string{"method1", "method2", "method3"}
		repo.GetAvailableFaktTradeMethodsMock.Set(
			func(_ context.Context) ([]string, error) {
				return expectedMethods, nil
			},
		)
	case "repository error":
		repo.GetAvailableFaktTradeMethodsMock.Set(
			func(_ context.Context) ([]string, error) {
				return nil, errors.New("database error")
			},
		)
	}

	return repo, customerSupplierRepo, telegramService, configRepo
}

func TestService_ProcessMinimalDumpingContracts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		threshold float64
		wantErr   assert.ErrorAssertionFunc
	}{
		{
			name:      "success",
			threshold: 0.75,
			wantErr:   assert.NoError,
		},
		{
			name:      "repository error",
			threshold: 0.75,
			wantErr: func(t assert.TestingT, err error, _ ...interface{}) bool {
				return assert.Error(t, err) && assert.Contains(t, err.Error(), "processing error")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			repo, customerSupplierRepo, telegramService, configRepo := prepareProcessMinimalDumpingContracts(
				t,
				tt.name,
				tt.threshold,
			)

			service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
				repo,
				customerSupplierRepo,
				configRepo,
				telegramService,
				nil,
			)

			err := service.ProcessMinimalDumpingContracts(ctx)

			tt.wantErr(t, err)
		})
	}
}

func prepareProcessMinimalDumpingContracts(
	t *testing.T,
	testCase string,
	threshold float64,
) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock, *mocks.TelegramServiceMock, *mocks.ConfigRepositoryMock) {
	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(mc)
	customerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
	telegramService := mocks.NewTelegramServiceMock(mc)
	configRepo := mocks.NewConfigRepositoryMock(mc)
	configRepo.GetBusinessConfigMock.Optional().Return(serviceconfig.BusinessConfig{
		MinimalDumpingPercentageThreshold: threshold,
		IndicatorSumThreshold:             10000000.0,
	}, nil)

	switch testCase {
	case "success":
		repo.ProcessMinimalDumpingContractsMock.Set(
			func(_ context.Context, _, _ float64) error {
				return nil
			},
		)
	case "repository error":
		repo.ProcessMinimalDumpingContractsMock.Set(
			func(_ context.Context, _, _ float64) error {
				return errors.New("processing error")
			},
		)
	}

	return repo, customerSupplierRepo, telegramService, configRepo
}

func TestService_UpdateMinimalDumpingContract(t *testing.T) {
	t.Parallel()

	updateRequest := common.UpdateRequest{
		IndicatorID: 123,
		Status:      common.Done,
		Login:       "testuser",
		Reason:      lo.ToPtr("Test reason"),
	}

	tests := []struct {
		name    string
		request common.UpdateRequest
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name:    "success with telegram notification",
			request: updateRequest,
			wantErr: assert.NoError,
		},
		{
			name:    "failure when telegram notification fails",
			request: updateRequest,
			wantErr: func(t assert.TestingT, err error, _ ...interface{}) bool {
				return assert.Error(t, err) && assert.Contains(t, err.Error(), "telegram error")
			},
		},
		{
			name:    "repository error",
			request: updateRequest,
			wantErr: func(t assert.TestingT, err error, _ ...interface{}) bool {
				return assert.Error(t, err) &&
					assert.Equal(
						t,
						"minimal_dumping.Service.UpdateMinimalDumpingContract: update error",
						err.Error(),
					)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			repo, customerSupplierRepo, telegramService, configRepo := prepareUpdateMinimalDumpingContract(
				t,
				tt.name,
				tt.request,
			)

			service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
				repo,
				customerSupplierRepo,
				configRepo,
				telegramService,
				nil,
			)

			err := service.UpdateMinimalDumpingContract(ctx, tt.request)

			tt.wantErr(t, err)
		})
	}
}

func prepareUpdateMinimalDumpingContract(
	t *testing.T,
	testCase string,
	_ common.UpdateRequest,
) (*mocks.RepositoryMock, *mocks.CustomerSupplierRepositoryMock, *mocks.TelegramServiceMock, *mocks.ConfigRepositoryMock) {
	repo, customerSupplierRepo, telegramService, configRepo := prepare(t)

	switch testCase {
	case "success with telegram notification":
		repo.UpdateMinimalDumpingContractMock.Set(
			func(_ context.Context, _ common.UpdateRequest) error {
				return nil
			},
		)
		telegramService.NotifyCloseIndicatorMock.Set(
			func(_ context.Context, _ common.UpdateRequest) error {
				return nil
			},
		)
	case "failure when telegram notification fails":
		repo.UpdateMinimalDumpingContractMock.Set(
			func(_ context.Context, _ common.UpdateRequest) error {
				return nil
			},
		)
		telegramService.NotifyCloseIndicatorMock.Set(
			func(_ context.Context, _ common.UpdateRequest) error {
				return errors.New("telegram error")
			},
		)
	case "repository error":
		repo.UpdateMinimalDumpingContractMock.Set(
			func(_ context.Context, _ common.UpdateRequest) error {
				return errors.New("update error")
			},
		)
	}

	return repo, customerSupplierRepo, telegramService, configRepo
}
