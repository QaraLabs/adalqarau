package super_dumping_test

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

	dumping_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	"github.com/stretchr/testify/assert"
)

// MockRepository mocks the dumping contracts repository.
type MockRepository struct {
	processDumpingContracts       func(ctx context.Context, percentageThreshold, sumThreshold float64) error
	getDumpingContracts           func(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.DumpingContract, error)
	getTotalDumpingContractsCount func(ctx context.Context, filter export.GetIndicatorFilter) (int64, error)
	getAvailableYears             func(ctx context.Context) ([]int32, error)
	getAvailableFaktTradeMethods  func(ctx context.Context) ([]string, error)
	updateDumpingContract         func(ctx context.Context, updateRequest common.UpdateRequest) error
}

func (m *MockRepository) ProcessDumpingContracts(
	ctx context.Context,
	percentageThreshold, sumThreshold float64,
) error {
	if m.processDumpingContracts != nil {
		return m.processDumpingContracts(ctx, percentageThreshold, sumThreshold)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) GetDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.DumpingContract, error) {
	if m.getDumpingContracts != nil {
		return m.getDumpingContracts(ctx, filter)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetTotalDumpingContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	if m.getTotalDumpingContractsCount != nil {
		return m.getTotalDumpingContractsCount(ctx, filter)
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

func (m *MockRepository) UpdateDumpingContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if m.updateDumpingContract != nil {
		return m.updateDumpingContract(ctx, updateRequest)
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

func TestNewDumpingContractsService(t *testing.T) {
	t.Parallel()
	repo := &MockRepository{}
	customerSupplierRepo := &MockCustomerSupplierRepository{}
	telegramService := &MockTelegramService{}
	configRepo := &MockConfigRepository{}

	service := dumping_contracts.NewDumpingContractsService(
		repo,
		customerSupplierRepo,
		configRepo,
		telegramService,
		nil,
	)

	assert.NotNil(t, service)
}
