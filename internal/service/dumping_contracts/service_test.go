package dumping_contracts

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/stretchr/testify/assert"
)

// MockRepository mocks the dumping contracts repository.
type MockRepository struct {
	processDumpingContracts       func(ctx context.Context, threshold float64) error
	getDumpingContracts           func(ctx context.Context, filter models.GetIndicatorFilter) ([]models.DumpingContract, error)
	getTotalDumpingContractsCount func(ctx context.Context, filter models.GetIndicatorFilter) (int64, error)
	getAvailableYears             func(ctx context.Context) ([]int32, error)
	getAvailableFaktTradeMethods  func(ctx context.Context) ([]string, error)
	updateDumpingContract         func(ctx context.Context, updateRequest models.UpdateRequest) error
}

func (m *MockRepository) ProcessDumpingContracts(ctx context.Context, threshold float64) error {
	if m.processDumpingContracts != nil {
		return m.processDumpingContracts(ctx, threshold)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) GetDumpingContracts(
	ctx context.Context,
	filter models.GetIndicatorFilter,
) ([]models.DumpingContract, error) {
	if m.getDumpingContracts != nil {
		return m.getDumpingContracts(ctx, filter)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetTotalDumpingContractsCount(
	ctx context.Context,
	filter models.GetIndicatorFilter,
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
	updateRequest models.UpdateRequest,
) error {
	if m.updateDumpingContract != nil {
		return m.updateDumpingContract(ctx, updateRequest)
	}
	return errors.New("not implemented")
}

// MockCustomerSupplierRepository mocks the customer supplier repository.
type MockCustomerSupplierRepository struct {
	getCompanyByBIN    func(ctx context.Context, bin string) (*models.Company, error)
	getCompaniesByBINs func(ctx context.Context, bins []string) (map[string]*models.Company, error)
}

func (m *MockCustomerSupplierRepository) GetCompanyByBIN(
	ctx context.Context,
	bin string,
) (*models.Company, error) {
	if m.getCompanyByBIN != nil {
		return m.getCompanyByBIN(ctx, bin)
	}
	return nil, errors.New("not implemented")
}

func (m *MockCustomerSupplierRepository) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*models.Company, error) {
	if m.getCompaniesByBINs != nil {
		return m.getCompaniesByBINs(ctx, bins)
	}
	return nil, errors.New("not implemented")
}

// MockTelegramService mocks the telegram service.
type MockTelegramService struct {
	notifyCloseIndicator func(ctx context.Context, updateReq models.UpdateRequest) error
}

func (m *MockTelegramService) NotifyCloseIndicator(
	ctx context.Context,
	updateReq models.UpdateRequest,
) error {
	if m.notifyCloseIndicator != nil {
		return m.notifyCloseIndicator(ctx, updateReq)
	}
	return nil
}

func TestNewDumpingContractsService(t *testing.T) {
	repo := &MockRepository{}
	customerSupplierRepo := &MockCustomerSupplierRepository{}
	telegramService := &MockTelegramService{}
	threshold := 0.5

	service := NewDumpingContractsService(repo, customerSupplierRepo, threshold, telegramService)

	assert.NotNil(t, service)
	assert.Equal(t, repo, service.repo)
	assert.Equal(t, customerSupplierRepo, service.customerSupplierRepo)
	assert.InEpsilon(t, threshold, service.threshold, 0.0001)
	assert.Equal(t, telegramService, service.telegramService)
}
