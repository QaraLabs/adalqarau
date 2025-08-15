package problematic_contracts_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/stretchr/testify/assert"
)

// MockRepository mocks the problematic contracts repository.
type MockRepository struct {
	fetchContracts                    func(ctx context.Context) ([]analysis.ProblematicContract, error)
	processProblematicContracts       func(ctx context.Context, contract analysis.ProblematicContract) error
	getProblematicContracts           func(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ProblematicContract, error)
	getTotalProblematicContractsCount func(ctx context.Context, filter export.GetIndicatorFilter) (int64, error)
	getAvailableYears                 func(ctx context.Context) ([]int32, error)
	getAvailableFaktTradeMethods      func(ctx context.Context) ([]string, error)
	updateProblematicContract         func(ctx context.Context, updateRequest common.UpdateRequest) error
}

func (m *MockRepository) FetchContracts(
	ctx context.Context,
) ([]analysis.ProblematicContract, error) {
	if m.fetchContracts != nil {
		return m.fetchContracts(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) ProcessProblematicContracts(
	ctx context.Context,
	contract analysis.ProblematicContract,
) error {
	if m.processProblematicContracts != nil {
		return m.processProblematicContracts(ctx, contract)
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

func TestNewProblematicContractService(t *testing.T) {
	t.Parallel()
	repo := &MockRepository{}
	customerSupplierRepo := &MockCustomerSupplierRepository{}
	telegramService := &MockTelegramService{}

	service := problematic_contracts.NewProblematicContractService(
		repo,
		customerSupplierRepo,
		telegramService,
	)

	assert.NotNil(t, service)
}
