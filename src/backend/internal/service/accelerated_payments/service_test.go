package accelerated_payments_test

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

	problematic_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	"github.com/stretchr/testify/assert"
)

// MockRepository mocks the problematic contracts repository.
type MockRepository struct {
	processProblematicContracts       func(ctx context.Context, paymentDays int, sumThreshold float64) error
	getProblematicContracts           func(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ProblematicContract, error)
	getTotalProblematicContractsCount func(ctx context.Context, filter export.GetIndicatorFilter) (int64, error)
	getAvailableYears                 func(ctx context.Context) ([]int32, error)
	getAvailableFaktTradeMethods      func(ctx context.Context) ([]string, error)
	updateProblematicContract         func(ctx context.Context, updateRequest common.UpdateRequest) error
}

func (m *MockRepository) ProcessProblematicContracts(
	ctx context.Context,
	paymentDays int,
	sumThreshold float64,
) error {
	if m.processProblematicContracts != nil {
		return m.processProblematicContracts(ctx, paymentDays, sumThreshold)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) GetProblematicContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ProblematicContract, error) {
	if m.getProblematicContracts != nil {
		return m.getProblematicContracts(ctx, filter)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetTotalProblematicContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	if m.getTotalProblematicContractsCount != nil {
		return m.getTotalProblematicContractsCount(ctx, filter)
	}
	return 0, errors.New("not implemented")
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

func (m *MockRepository) UpdateProblematicContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if m.updateProblematicContract != nil {
		return m.updateProblematicContract(ctx, updateRequest)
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

func TestNewProblematicContractService(t *testing.T) {
	t.Parallel()
	repo := &MockRepository{}
	customerSupplierRepo := &MockCustomerSupplierRepository{}
	configRepo := &MockConfigRepository{}
	telegramService := &MockTelegramService{}

	service := problematic_contracts.NewProblematicContractService(
		repo,
		customerSupplierRepo,
		configRepo,
		telegramService,
		nil,
	)

	assert.NotNil(t, service)
}
