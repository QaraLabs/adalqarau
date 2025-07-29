package minimal_dumping_contracts_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
	"github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stringPtr(s string) *string {
	return &s
}

func TestNewMinimalDumpingContractsService(t *testing.T) {
	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(mc)
	customerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
	telegramService := mocks.NewTelegramServiceMock(mc)
	threshold := 0.5

	service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
		repo,
		customerSupplierRepo,
		threshold,
		telegramService,
	)

	require.NotNil(t, service)
}

func TestService_GetMinimalDumpingContracts(t *testing.T) {
	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(mc)
	customerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
	telegramService := mocks.NewTelegramServiceMock(mc)
	service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
		repo,
		customerSupplierRepo,
		0.5,
		telegramService,
	)

	ctx := t.Context()
	filter := export.GetIndicatorFilter{
		Limit:  10,
		Offset: 0,
	}

	t.Run("success", func(t *testing.T) {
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

		// Mock repository calls
		repo.GetMinimalDumpingContractsMock.Expect(ctx, filter).Return(expectedContracts, nil)
		repo.GetTotalMinimalDumpingContractsCountMock.Expect(ctx, filter).Return(expectedCount, nil)

		// Mock customer supplier repository calls for enrichment
		emptyCompanies := make(map[string]*company.Company)
		// The service calls GetCompaniesByBINs twice - once for suppliers, once for customers
		// We need to allow any combination of BINs since the order may vary
		customerSupplierRepo.GetCompaniesByBINsMock.Set(
			func(_ context.Context, _ []string) (map[string]*company.Company, error) {
				return emptyCompanies, nil
			},
		)

		contracts, count, err := service.GetMinimalDumpingContracts(ctx, filter)

		require.NoError(t, err)
		assert.Equal(t, expectedContracts, contracts)
		assert.Equal(t, int(expectedCount), count)
	})

	t.Run("repository error on get contracts", func(t *testing.T) {
		expectedErr := errors.New("database error")
		repo.GetMinimalDumpingContractsMock.Expect(ctx, filter).Return(nil, expectedErr)

		contracts, count, err := service.GetMinimalDumpingContracts(ctx, filter)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get minimal dumping contracts")
		assert.Nil(t, contracts)
		assert.Equal(t, 0, count)
	})

	t.Run("repository error on get count", func(t *testing.T) {
		expectedContracts := []analysis.MinimalDumpingContract{
			{
				DumpingContractBase: analysis.DumpingContractBase{
					ID:          1,
					CustomerBIN: "123456789012",
					SupplierBIN: "987654321098",
				},
			},
		}
		expectedErr := errors.New("count error")

		repo.GetMinimalDumpingContractsMock.Expect(ctx, filter).Return(expectedContracts, nil)
		repo.GetTotalMinimalDumpingContractsCountMock.Expect(ctx, filter).
			Return(int64(0), expectedErr)

		contracts, count, err := service.GetMinimalDumpingContracts(ctx, filter)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get total count")
		assert.Nil(t, contracts)
		assert.Equal(t, 0, count)
	})
}

func TestService_GetAvailableYears(t *testing.T) {
	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(mc)
	customerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
	telegramService := mocks.NewTelegramServiceMock(mc)
	service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
		repo,
		customerSupplierRepo,
		0.5,
		telegramService,
	)

	ctx := t.Context()

	t.Run("success", func(t *testing.T) {
		expectedYears := []int32{2020, 2021, 2022, 2023}
		repo.GetAvailableYearsMock.Expect(ctx).Return(expectedYears, nil)

		years, err := service.GetAvailableYears(ctx)

		require.NoError(t, err)
		assert.Equal(t, expectedYears, years)
	})

	t.Run("repository error", func(t *testing.T) {
		expectedErr := errors.New("database error")
		repo.GetAvailableYearsMock.Expect(ctx).Return(nil, expectedErr)

		years, err := service.GetAvailableYears(ctx)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get available years")
		assert.Nil(t, years)
	})
}

func TestService_GetAvailableFaktTradeMethods(t *testing.T) {
	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(mc)
	customerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
	telegramService := mocks.NewTelegramServiceMock(mc)
	service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
		repo,
		customerSupplierRepo,
		0.5,
		telegramService,
	)

	ctx := t.Context()

	t.Run("success", func(t *testing.T) {
		expectedMethods := []string{"method1", "method2", "method3"}
		repo.GetAvailableFaktTradeMethodsMock.Expect(ctx).Return(expectedMethods, nil)

		methods, err := service.GetAvailableFaktTradeMethods(ctx)

		require.NoError(t, err)
		assert.Equal(t, expectedMethods, methods)
	})

	t.Run("repository error", func(t *testing.T) {
		expectedErr := errors.New("database error")
		repo.GetAvailableFaktTradeMethodsMock.Expect(ctx).Return(nil, expectedErr)

		methods, err := service.GetAvailableFaktTradeMethods(ctx)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get available fakt trade methods")
		assert.Nil(t, methods)
	})
}

func TestService_ProcessMinimalDumpingContracts(t *testing.T) {
	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(mc)
	customerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
	telegramService := mocks.NewTelegramServiceMock(mc)
	threshold := 0.75
	service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
		repo,
		customerSupplierRepo,
		threshold,
		telegramService,
	)

	ctx := t.Context()

	t.Run("success", func(t *testing.T) {
		repo.ProcessMinimalDumpingContractsMock.Expect(ctx, threshold).Return(nil)

		err := service.ProcessMinimalDumpingContracts(ctx)

		require.NoError(t, err)
	})

	t.Run("repository error", func(t *testing.T) {
		expectedErr := errors.New("processing error")
		repo.ProcessMinimalDumpingContractsMock.Expect(ctx, threshold).Return(expectedErr)

		err := service.ProcessMinimalDumpingContracts(ctx)

		require.Error(t, err)
		assert.Equal(t, expectedErr, err)
	})
}

func TestService_UpdateMinimalDumpingContract(t *testing.T) {
	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(mc)
	customerSupplierRepo := mocks.NewCustomerSupplierRepositoryMock(mc)
	telegramService := mocks.NewTelegramServiceMock(mc)
	service := minimal_dumping_contracts.NewMinimalDumpingContractsService(
		repo,
		customerSupplierRepo,
		0.5,
		telegramService,
	)

	ctx := t.Context()
	updateRequest := common.UpdateRequest{
		IndicatorID: 123,
		Status:      common.Done,
		Login:       "testuser",
		Reason:      stringPtr("Test reason"),
	}

	t.Run("success with telegram notification", func(t *testing.T) {
		repo.UpdateMinimalDumpingContractMock.Expect(ctx, updateRequest).Return(nil)
		telegramService.NotifyCloseIndicatorMock.Expect(ctx, updateRequest).Return(nil)

		err := service.UpdateMinimalDumpingContract(ctx, updateRequest)

		require.NoError(t, err)
	})

	t.Run("success with telegram notification failure (should not fail)", func(t *testing.T) {
		repo.UpdateMinimalDumpingContractMock.Expect(ctx, updateRequest).Return(nil)
		telegramService.NotifyCloseIndicatorMock.Expect(ctx, updateRequest).
			Return(errors.New("telegram error"))

		err := service.UpdateMinimalDumpingContract(ctx, updateRequest)

		require.NoError(t, err) // Should still succeed despite telegram error
	})

	t.Run("success with nil telegram service", func(t *testing.T) {
		serviceWithoutTelegram := minimal_dumping_contracts.NewMinimalDumpingContractsService(
			repo,
			customerSupplierRepo,
			0.5,
			nil,
		)
		repo.UpdateMinimalDumpingContractMock.Expect(ctx, updateRequest).Return(nil)

		err := serviceWithoutTelegram.UpdateMinimalDumpingContract(ctx, updateRequest)

		require.NoError(t, err)
	})

	t.Run("repository error", func(t *testing.T) {
		expectedErr := errors.New("update error")
		repo.UpdateMinimalDumpingContractMock.Expect(ctx, updateRequest).Return(expectedErr)

		err := service.UpdateMinimalDumpingContract(ctx, updateRequest)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to update minimal dumping contract")
	})
}
