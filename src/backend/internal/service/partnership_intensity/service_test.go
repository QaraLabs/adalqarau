package service_test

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

	customersupplierpair "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	"github.com/stretchr/testify/assert"
)

// MockRepository mocks the customer supplier pair repository.
type MockRepository struct {
	processContractsForPairs           func(ctx context.Context, threshold float64, minCount int) error
	getCustomerSupplierPairs           func(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.CustomerSupplierPair, error)
	getTotalCustomerSupplierPairsCount func(ctx context.Context, filter export.GetIndicatorFilter) (int64, error)
	updateCustomerSupplierPair         func(ctx context.Context, updateRequest common.UpdateRequest) error
}

func (m *MockRepository) ProcessContractsForPairs(
	ctx context.Context,
	threshold float64,
	minCount int,
) error {
	if m.processContractsForPairs != nil {
		return m.processContractsForPairs(ctx, threshold, minCount)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) GetCustomerSupplierPairs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.CustomerSupplierPair, error) {
	if m.getCustomerSupplierPairs != nil {
		return m.getCustomerSupplierPairs(ctx, filter)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetTotalCustomerSupplierPairsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	if m.getTotalCustomerSupplierPairsCount != nil {
		return m.getTotalCustomerSupplierPairsCount(ctx, filter)
	}
	return 0, errors.New("not implemented")
}

func (m *MockRepository) UpdateCustomerSupplierPair(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if m.updateCustomerSupplierPair != nil {
		return m.updateCustomerSupplierPair(ctx, updateRequest)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) GetLastUpdatedAt(_ context.Context) (*time.Time, error) {
	zero := time.Time{}
	return &zero, nil
}

func (m *MockRepository) GetPartnershipContracts(
	_ context.Context,
	_ string,
	_ string,
	_ int32,
	_ []int32,
	_ int32,
	_ int32,
) ([]contract.Contract, int64, error) {
	return nil, 0, errors.New("not implemented")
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

func TestNewCustomerSupplierPairService(t *testing.T) {
	t.Parallel()
	repo := &MockRepository{}
	customerSupplierRepo := &MockCustomerSupplierRepository{}
	configRepo := &MockConfigRepository{}
	telegramService := &MockTelegramService{}

	service := customersupplierpair.NewCustomerSupplierPairService(
		repo,
		customerSupplierRepo,
		configRepo,
		telegramService,
		nil,
	)

	assert.NotNil(t, service)
}
