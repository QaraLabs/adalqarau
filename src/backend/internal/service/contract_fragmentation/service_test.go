package contract_fragmentation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	contract_fragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Full mock implementation for comprehensive testing
type fullRepositoryMock struct {
	getContractFragmentationsFunc    func(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ContractFragmentation, error)
	getTotalCountFunc                func(ctx context.Context, filter export.GetIndicatorFilter) (int64, error)
	getContractsFunc                 func(ctx context.Context, ids []int64, minSum, maxSum float64) (map[int64][]analysis.ContractFragmentationContract, error)
	processFunc                      func(ctx context.Context, monthRange int, minSum, maxSum float64) error
	getAvailableYearsFunc            func(ctx context.Context) ([]int32, error)
	getAvailableFaktTradeMethodsFunc func(ctx context.Context) ([]string, error)
	updateFunc                       func(ctx context.Context, req common.UpdateRequest) error
	getLastProcessedIDFunc           func(ctx context.Context, entityType string) (int64, error)
	updateLastProcessedIDFunc        func(ctx context.Context, entityType string, lastID int64) error
	getMaxContractIDFunc             func(ctx context.Context) (int64, error)
}

func (m *fullRepositoryMock) GetContractFragmentations(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, error) {
	if m.getContractFragmentationsFunc != nil {
		return m.getContractFragmentationsFunc(ctx, filter)
	}
	return []analysis.ContractFragmentation{}, nil
}

func (m *fullRepositoryMock) GetTotalContractFragmentationsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	if m.getTotalCountFunc != nil {
		return m.getTotalCountFunc(ctx, filter)
	}
	return 0, nil
}

func (m *fullRepositoryMock) GetContractFragmentationContracts(
	ctx context.Context,
	ids []int64,
	minSum, maxSum float64,
) (map[int64][]analysis.ContractFragmentationContract, error) {
	if m.getContractsFunc != nil {
		return m.getContractsFunc(ctx, ids, minSum, maxSum)
	}
	return map[int64][]analysis.ContractFragmentationContract{}, nil
}

func (m *fullRepositoryMock) ProcessContractFragmentations(
	ctx context.Context,
	monthRange int,
	minSum, maxSum float64,
) error {
	if m.processFunc != nil {
		return m.processFunc(ctx, monthRange, minSum, maxSum)
	}
	return nil
}

func (m *fullRepositoryMock) GetAvailableYears(ctx context.Context) ([]int32, error) {
	if m.getAvailableYearsFunc != nil {
		return m.getAvailableYearsFunc(ctx)
	}
	return []int32{}, nil
}

func (m *fullRepositoryMock) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	if m.getAvailableFaktTradeMethodsFunc != nil {
		return m.getAvailableFaktTradeMethodsFunc(ctx)
	}
	return []string{}, nil
}

func (m *fullRepositoryMock) UpdateContractFragmentation(
	ctx context.Context,
	req common.UpdateRequest,
) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, req)
	}
	return nil
}

func (m *fullRepositoryMock) GetLastProcessedID(
	ctx context.Context,
	entityType string,
) (int64, error) {
	if m.getLastProcessedIDFunc != nil {
		return m.getLastProcessedIDFunc(ctx, entityType)
	}
	return 0, nil
}

func (m *fullRepositoryMock) UpdateLastProcessedID(
	ctx context.Context,
	entityType string,
	lastID int64,
) error {
	if m.updateLastProcessedIDFunc != nil {
		return m.updateLastProcessedIDFunc(ctx, entityType, lastID)
	}
	return nil
}

func (m *fullRepositoryMock) GetMaxContractID(ctx context.Context) (int64, error) {
	if m.getMaxContractIDFunc != nil {
		return m.getMaxContractIDFunc(ctx)
	}
	return 0, nil
}

func (m *fullRepositoryMock) GetLastUpdatedAt(_ context.Context) (*time.Time, error) {
	zero := time.Time{}
	return &zero, nil
}

type fullCustomerSupplierMock struct {
	getByBINFunc  func(ctx context.Context, bin string) (*company.Company, error)
	getByBINsFunc func(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

func (m *fullCustomerSupplierMock) GetCompanyByBIN(
	ctx context.Context,
	bin string,
) (*company.Company, error) {
	if m.getByBINFunc != nil {
		return m.getByBINFunc(ctx, bin)
	}
	return &company.Company{}, nil
}

func (m *fullCustomerSupplierMock) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	if m.getByBINsFunc != nil {
		return m.getByBINsFunc(ctx, bins)
	}
	return map[string]*company.Company{}, nil
}

type fullTelegramMock struct {
	notifyFunc func(ctx context.Context, req common.UpdateRequest) error
}

func (m *fullTelegramMock) NotifyCloseIndicator(
	ctx context.Context,
	req common.UpdateRequest,
) error {
	if m.notifyFunc != nil {
		return m.notifyFunc(ctx, req)
	}
	return nil
}

type fullConfigMock struct {
	getConfigFunc func(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

func (m *fullConfigMock) GetBusinessConfig(
	ctx context.Context,
) (serviceconfig.BusinessConfig, error) {
	if m.getConfigFunc != nil {
		return m.getConfigFunc(ctx)
	}
	return serviceconfig.DefaultBusinessConfig(), nil
}

func TestNewContractFragmentationService(t *testing.T) {
	t.Parallel()

	repo := &fullRepositoryMock{}
	customerSupplierRepo := &fullCustomerSupplierMock{}
	configRepo := &fullConfigMock{}
	telegramService := &fullTelegramMock{}

	service := contract_fragmentation.NewContractFragmentationService(
		repo,
		customerSupplierRepo,
		configRepo,
		telegramService,
		nil,
	)

	assert.NotNil(t, service)
}

func TestService_GetContractFragmentations_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	fragmentations := []analysis.ContractFragmentation{
		{
			ID:          1,
			SupplierBIN: "111111111111",
			CustomerBIN: "222222222222",
		},
		{
			ID:          2,
			SupplierBIN: "333333333333",
			CustomerBIN: "444444444444",
		},
	}

	contracts := map[int64][]analysis.ContractFragmentationContract{
		1: {{ID: 100}},
		2: {{ID: 200}},
	}

	companies := map[string]*company.Company{
		"111111111111": {BIN: "111111111111", NameRu: "Supplier 1"},
		"222222222222": {BIN: "222222222222", NameRu: "Customer 1"},
		"333333333333": {BIN: "333333333333", NameRu: "Supplier 2"},
		"444444444444": {BIN: "444444444444", NameRu: "Customer 2"},
	}

	repo := &fullRepositoryMock{
		getContractFragmentationsFunc: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.ContractFragmentation, error) {
			return fragmentations, nil
		},
		getTotalCountFunc: func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
			return 2, nil
		},
		getContractsFunc: func(_ context.Context, _ []int64, _, _ float64) (map[int64][]analysis.ContractFragmentationContract, error) {
			return contracts, nil
		},
	}

	customerSupplierRepo := &fullCustomerSupplierMock{
		getByBINsFunc: func(_ context.Context, _ []string) (map[string]*company.Company, error) {
			return companies, nil
		},
	}

	service := contract_fragmentation.NewContractFragmentationService(
		repo, customerSupplierRepo, &fullConfigMock{}, &fullTelegramMock{}, nil,
	)

	filter := export.GetIndicatorFilter{}
	result, count, err := service.GetContractFragmentations(ctx, filter)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, 2, count)
	assert.Len(t, result[0].Contracts, 1)
	assert.Len(t, result[1].Contracts, 1)
}

func TestService_GetContractFragmentations_Empty(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &fullRepositoryMock{
		getContractFragmentationsFunc: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.ContractFragmentation, error) {
			return []analysis.ContractFragmentation{}, nil
		},
		getTotalCountFunc: func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
			return 0, nil
		},
	}

	service := contract_fragmentation.NewContractFragmentationService(
		repo, &fullCustomerSupplierMock{}, &fullConfigMock{}, &fullTelegramMock{}, nil,
	)

	filter := export.GetIndicatorFilter{}
	result, count, err := service.GetContractFragmentations(ctx, filter)

	require.NoError(t, err)
	assert.Empty(t, result)
	assert.Equal(t, 0, count)
}

func TestService_GetContractFragmentations_RepoError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &fullRepositoryMock{
		getContractFragmentationsFunc: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.ContractFragmentation, error) {
			return nil, errors.New("database error")
		},
	}

	service := contract_fragmentation.NewContractFragmentationService(
		repo, &fullCustomerSupplierMock{}, &fullConfigMock{}, &fullTelegramMock{}, nil,
	)

	filter := export.GetIndicatorFilter{}
	_, _, err := service.GetContractFragmentations(ctx, filter)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
}

func TestService_GetContractFragmentations_CountError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &fullRepositoryMock{
		getContractFragmentationsFunc: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.ContractFragmentation, error) {
			return []analysis.ContractFragmentation{}, nil
		},
		getTotalCountFunc: func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
			return 0, errors.New("count error")
		},
	}

	service := contract_fragmentation.NewContractFragmentationService(
		repo, &fullCustomerSupplierMock{}, &fullConfigMock{}, &fullTelegramMock{}, nil,
	)

	filter := export.GetIndicatorFilter{}
	_, _, err := service.GetContractFragmentations(ctx, filter)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "count error")
}

func TestService_GetAvailableYears_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	expectedYears := []int32{2022, 2023, 2024}

	repo := &fullRepositoryMock{
		getAvailableYearsFunc: func(_ context.Context) ([]int32, error) {
			return expectedYears, nil
		},
	}

	service := contract_fragmentation.NewContractFragmentationService(
		repo, &fullCustomerSupplierMock{}, &fullConfigMock{}, &fullTelegramMock{}, nil,
	)

	years, err := service.GetAvailableYears(ctx)

	require.NoError(t, err)
	assert.Equal(t, expectedYears, years)
}

func TestService_GetAvailableYears_Error(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &fullRepositoryMock{
		getAvailableYearsFunc: func(_ context.Context) ([]int32, error) {
			return nil, errors.New("query error")
		},
	}

	service := contract_fragmentation.NewContractFragmentationService(
		repo, &fullCustomerSupplierMock{}, &fullConfigMock{}, &fullTelegramMock{}, nil,
	)

	years, err := service.GetAvailableYears(ctx)

	require.Error(t, err)
	assert.Nil(t, years)
	assert.Contains(t, err.Error(), "query error")
}

func TestService_GetAvailableFaktTradeMethods_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	expectedMethods := []string{"method1", "method2", "method3"}

	repo := &fullRepositoryMock{
		getAvailableFaktTradeMethodsFunc: func(_ context.Context) ([]string, error) {
			return expectedMethods, nil
		},
	}

	service := contract_fragmentation.NewContractFragmentationService(
		repo, &fullCustomerSupplierMock{}, &fullConfigMock{}, &fullTelegramMock{}, nil,
	)

	methods, err := service.GetAvailableFaktTradeMethods(ctx)

	require.NoError(t, err)
	assert.Equal(t, expectedMethods, methods)
}

func TestService_GetAvailableFaktTradeMethods_Error(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &fullRepositoryMock{
		getAvailableFaktTradeMethodsFunc: func(_ context.Context) ([]string, error) {
			return nil, errors.New("query error")
		},
	}

	service := contract_fragmentation.NewContractFragmentationService(
		repo, &fullCustomerSupplierMock{}, &fullConfigMock{}, &fullTelegramMock{}, nil,
	)

	methods, err := service.GetAvailableFaktTradeMethods(ctx)

	require.Error(t, err)
	assert.Nil(t, methods)
	assert.Contains(t, err.Error(), "query error")
}

func TestService_EnrichContractFragmentations_Empty(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	service := contract_fragmentation.NewContractFragmentationService(
		&fullRepositoryMock{},
		&fullCustomerSupplierMock{},
		&fullConfigMock{},
		&fullTelegramMock{},
		nil,
	)

	result, err := service.EnrichContractFragmentations(ctx, []analysis.ContractFragmentation{})

	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestService_EnrichContractFragmentations_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	items := []analysis.ContractFragmentation{
		{ID: 1, SupplierBIN: "111111111111", CustomerBIN: "222222222222"},
		{ID: 2, SupplierBIN: "333333333333", CustomerBIN: "444444444444"},
	}

	companies := map[string]*company.Company{
		"111111111111": {BIN: "111111111111", NameRu: "Supplier 1"},
		"222222222222": {BIN: "222222222222", NameRu: "Customer 1"},
		"333333333333": {BIN: "333333333333", NameRu: "Supplier 2"},
		"444444444444": {BIN: "444444444444", NameRu: "Customer 2"},
	}

	customerSupplierRepo := &fullCustomerSupplierMock{
		getByBINsFunc: func(_ context.Context, _ []string) (map[string]*company.Company, error) {
			return companies, nil
		},
	}

	service := contract_fragmentation.NewContractFragmentationService(
		&fullRepositoryMock{}, customerSupplierRepo, &fullConfigMock{}, &fullTelegramMock{}, nil,
	)

	result, err := service.EnrichContractFragmentations(ctx, items)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Supplier 1", result[0].Supplier.NameRu)
	assert.Equal(t, "Customer 1", result[0].Customer.NameRu)
}

func TestService_EnrichContractFragmentations_SupplierError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	items := []analysis.ContractFragmentation{
		{ID: 1, SupplierBIN: "111111111111", CustomerBIN: "222222222222"},
	}

	customerSupplierRepo := &fullCustomerSupplierMock{
		getByBINsFunc: func(_ context.Context, _ []string) (map[string]*company.Company, error) {
			return nil, errors.New("supplier fetch error")
		},
	}

	service := contract_fragmentation.NewContractFragmentationService(
		&fullRepositoryMock{}, customerSupplierRepo, &fullConfigMock{}, &fullTelegramMock{}, nil,
	)

	_, err := service.EnrichContractFragmentations(ctx, items)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "supplier fetch error")
}
