package contract_sum_increase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"

	contract_diff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockRepository mocks the contract diff repository.
type MockRepository struct {
	getContractDiffs             func(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ContractDiff, error)
	getTotalContractDiffsCount   func(ctx context.Context, filter export.GetIndicatorFilter) (int64, error)
	processContractDiffs         func(ctx context.Context, percentageThreshold, sumThreshold float64) error
	getContractDiffByRootID      func(ctx context.Context, rootContractID int64) (*analysis.ContractDiff, error)
	getContractsByRootID         func(ctx context.Context, rootContractID int64) ([]contract.Contract, error)
	getAvailableYears            func(ctx context.Context) ([]int32, error)
	getAvailableFaktTradeMethods func(ctx context.Context) ([]string, error)
	updateContractDiff           func(ctx context.Context, updateRequest common.UpdateRequest) error
}

func (m *MockRepository) GetContractDiffs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractDiff, error) {
	if m.getContractDiffs != nil {
		return m.getContractDiffs(ctx, filter)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetTotalContractDiffsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	if m.getTotalContractDiffsCount != nil {
		return m.getTotalContractDiffsCount(ctx, filter)
	}
	return 0, errors.New("not implemented")
}

func (m *MockRepository) ProcessContractDiffs(
	ctx context.Context,
	percentageThreshold, sumThreshold float64,
) error {
	if m.processContractDiffs != nil {
		return m.processContractDiffs(ctx, percentageThreshold, sumThreshold)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) GetContractDiffByRootID(
	ctx context.Context,
	rootContractID int64,
) (*analysis.ContractDiff, error) {
	if m.getContractDiffByRootID != nil {
		return m.getContractDiffByRootID(ctx, rootContractID)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetContractsByRootID(
	ctx context.Context,
	rootContractID int64,
) ([]contract.Contract, error) {
	if m.getContractsByRootID != nil {
		return m.getContractsByRootID(ctx, rootContractID)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	if m.getAvailableYears != nil {
		return m.getAvailableYears(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	if m.getAvailableFaktTradeMethods != nil {
		return m.getAvailableFaktTradeMethods(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) UpdateContractDiff(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if m.updateContractDiff != nil {
		return m.updateContractDiff(ctx, updateRequest)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) GetLastUpdatedAt(_ context.Context) (*time.Time, error) {
	zero := time.Time{}
	return &zero, nil
}

// MockCustomerSupplierRepository mocks the customer supplier repository.
type MockCustomerSupplierRepository struct {
	getCompanyByBIN    func(ctx context.Context, bin string) (*company.Company, error)
	getCompaniesByBINs func(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

func (m *MockCustomerSupplierRepository) GetCompanyByBIN(
	ctx context.Context,
	bin string,
) (*company.Company, error) {
	if m.getCompanyByBIN != nil {
		return m.getCompanyByBIN(ctx, bin)
	}
	return nil, errors.New("not implemented")
}

func (m *MockCustomerSupplierRepository) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	if m.getCompaniesByBINs != nil {
		return m.getCompaniesByBINs(ctx, bins)
	}
	return nil, errors.New("not implemented")
}

// MockTelegramService mocks the telegram service.
type MockTelegramService struct {
	notifyCloseIndicator func(ctx context.Context, updateReq common.UpdateRequest) error
}

func (m *MockTelegramService) NotifyCloseIndicator(
	ctx context.Context,
	updateReq common.UpdateRequest,
) error {
	if m.notifyCloseIndicator != nil {
		return m.notifyCloseIndicator(ctx, updateReq)
	}
	return nil
}

// MockConfigRepository mocks the config repository.
type MockConfigRepository struct {
	getBusinessConfig func(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

func (m *MockConfigRepository) GetBusinessConfig(
	ctx context.Context,
) (serviceconfig.BusinessConfig, error) {
	if m.getBusinessConfig != nil {
		return m.getBusinessConfig(ctx)
	}
	return serviceconfig.DefaultBusinessConfig(), nil
}

func TestNewContractDiffService(t *testing.T) {
	t.Parallel()
	repo := &MockRepository{}
	customerSupplierRepo := &MockCustomerSupplierRepository{}
	configRepo := &MockConfigRepository{}
	telegramService := &MockTelegramService{}

	service := contract_diff.NewContractDiffService(
		repo,
		customerSupplierRepo,
		configRepo,
		telegramService,
		nil,
	)

	assert.NotNil(t, service)
}

func TestService_GetContractDiffs_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{
		Page:  1,
		Limit: 10,
	}

	contractDiffs := []analysis.ContractDiff{
		{
			ID:          1,
			SupplierBIN: "123456789012",
			CustomerBIN: "987654321098",
		},
		{
			ID:          2,
			SupplierBIN: "111111111111",
			CustomerBIN: "222222222222",
		},
	}

	companies := map[string]*company.Company{
		"123456789012": {BIN: "123456789012", NameRu: "Supplier 1"},
		"987654321098": {BIN: "987654321098", NameRu: "Customer 1"},
		"111111111111": {BIN: "111111111111", NameRu: "Supplier 2"},
		"222222222222": {BIN: "222222222222", NameRu: "Customer 2"},
	}

	repo := &MockRepository{
		getContractDiffs: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.ContractDiff, error) {
			return contractDiffs, nil
		},
		getTotalContractDiffsCount: func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
			return 2, nil
		},
	}

	customerSupplierRepo := &MockCustomerSupplierRepository{
		getCompaniesByBINs: func(_ context.Context, bins []string) (map[string]*company.Company, error) {
			result := make(map[string]*company.Company)
			for _, bin := range bins {
				if c, exists := companies[bin]; exists {
					result[bin] = c
				}
			}
			return result, nil
		},
	}

	service := contract_diff.NewContractDiffService(
		repo,
		customerSupplierRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetContractDiffs(ctx, filter)

	require.NoError(t, err)
	assert.Equal(t, 2, count)
	assert.Len(t, result, 2)

	// Check enrichment
	assert.Equal(t, "Supplier 1", result[0].Supplier.NameRu)
	assert.Equal(t, "Customer 1", result[0].Customer.NameRu)
	assert.Equal(t, "Supplier 2", result[1].Supplier.NameRu)
	assert.Equal(t, "Customer 2", result[1].Customer.NameRu)
}

func TestService_GetContractDiffs_RepositoryError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{}

	repo := &MockRepository{
		getContractDiffs: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.ContractDiff, error) {
			return nil, errors.New("repository error")
		},
	}

	service := contract_diff.NewContractDiffService(
		repo,
		&MockCustomerSupplierRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetContractDiffs(ctx, filter)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, 0, count)
	assert.Contains(t, err.Error(), "repository error")
}

func TestService_GetContractDiffsByRootContractID_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rootContractID := int64(123)

	contractDiff := &analysis.ContractDiff{
		ID:          1,
		SupplierBIN: "123456789012",
		CustomerBIN: "987654321098",
	}

	contracts := []contract.Contract{
		{ID: 1},
		{ID: 2},
	}

	repo := &MockRepository{
		getContractDiffByRootID: func(_ context.Context, _ int64) (*analysis.ContractDiff, error) {
			return contractDiff, nil
		},
		getContractsByRootID: func(_ context.Context, _ int64) ([]contract.Contract, error) {
			return contracts, nil
		},
	}

	customerSupplierRepo := &MockCustomerSupplierRepository{
		getCompanyByBIN: func(_ context.Context, bin string) (*company.Company, error) {
			if bin == "123456789012" {
				return &company.Company{BIN: bin, NameRu: "Supplier"}, nil
			}
			if bin == "987654321098" {
				return &company.Company{BIN: bin, NameRu: "Customer"}, nil
			}
			return nil, errors.New("company not found")
		},
	}

	service := contract_diff.NewContractDiffService(
		repo,
		customerSupplierRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	resultDiff, resultContracts, err := service.GetContractDiffsByRootContractID(
		ctx,
		rootContractID,
	)

	require.NoError(t, err)
	assert.NotNil(t, resultDiff)
	assert.Equal(t, contractDiff.ID, resultDiff.ID)
	assert.Equal(t, "Supplier", resultDiff.Supplier.NameRu)
	assert.Equal(t, "Customer", resultDiff.Customer.NameRu)
	assert.Equal(t, contracts, resultContracts)
}

func TestService_GetContractDiffsByRootContractID_NotFound(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rootContractID := int64(123)

	repo := &MockRepository{
		getContractDiffByRootID: func(_ context.Context, _ int64) (*analysis.ContractDiff, error) {
			return nil, errors.New("contract diff not found")
		},
	}

	service := contract_diff.NewContractDiffService(
		repo,
		&MockCustomerSupplierRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	resultDiff, resultContracts, err := service.GetContractDiffsByRootContractID(
		ctx,
		rootContractID,
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "contract diff not found")
	assert.Nil(t, resultDiff)
	assert.Nil(t, resultContracts)
}

func TestService_EnrichContractDiffs(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	contractDiffs := []analysis.ContractDiff{
		{
			ID:          1,
			SupplierBIN: "123456789012",
			CustomerBIN: "987654321098",
		},
		{
			ID:          2,
			SupplierBIN: "111111111111",
			CustomerBIN: "", // Empty customer BIN
		},
	}

	companies := map[string]*company.Company{
		"123456789012": {BIN: "123456789012", NameRu: "Supplier 1"},
		"987654321098": {BIN: "987654321098", NameRu: "Customer 1"},
		"111111111111": {BIN: "111111111111", NameRu: "Supplier 2"},
	}

	customerSupplierRepo := &MockCustomerSupplierRepository{
		getCompaniesByBINs: func(_ context.Context, bins []string) (map[string]*company.Company, error) {
			result := make(map[string]*company.Company)
			for _, bin := range bins {
				if c, exists := companies[bin]; exists {
					result[bin] = c
				}
			}
			return result, nil
		},
	}

	service := contract_diff.NewContractDiffService(
		&MockRepository{},
		customerSupplierRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, err := service.EnrichContractDiffs(ctx, contractDiffs)

	require.NoError(t, err)
	assert.Len(t, result, 2)

	// Check first contract diff is enriched
	assert.Equal(t, "Supplier 1", result[0].Supplier.NameRu)
	assert.Equal(t, "Customer 1", result[0].Customer.NameRu)

	// Check second contract diff has supplier but no customer
	assert.Equal(t, "Supplier 2", result[1].Supplier.NameRu)
	assert.Empty(t, result[1].Customer.NameRu) // Empty because no customer BIN
}

func TestService_EnrichSingleContractDiff(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	contractDiff := analysis.ContractDiff{
		ID:          1,
		SupplierBIN: "123456789012",
		CustomerBIN: "987654321098",
	}

	customerSupplierRepo := &MockCustomerSupplierRepository{
		getCompanyByBIN: func(_ context.Context, bin string) (*company.Company, error) {
			if bin == "123456789012" {
				return &company.Company{BIN: bin, NameRu: "Supplier"}, nil
			}
			if bin == "987654321098" {
				return &company.Company{BIN: bin, NameRu: "Customer"}, nil
			}
			return nil, errors.New("company not found")
		},
	}

	service := contract_diff.NewContractDiffService(
		&MockRepository{},
		customerSupplierRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, err := service.EnrichSingleContractDiff(ctx, contractDiff)

	require.NoError(t, err)
	assert.Equal(t, contractDiff.ID, result.ID)
	assert.Equal(t, "Supplier", result.Supplier.NameRu)
	assert.Equal(t, "Customer", result.Customer.NameRu)
}
