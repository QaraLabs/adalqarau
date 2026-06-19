package contractfragmentation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	contractfragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
)

type customerSupplierMock struct {
	getByBINsFunc func(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

func (m *customerSupplierMock) GetCompanyByBIN(
	context.Context,
	string,
) (*company.Company, error) {
	return &company.Company{}, nil
}

func (m *customerSupplierMock) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	if m.getByBINsFunc != nil {
		return m.getByBINsFunc(ctx, bins)
	}
	return map[string]*company.Company{}, nil
}

type configMock struct{}

func (m *configMock) GetBusinessConfig(context.Context) (serviceconfig.BusinessConfig, error) {
	return serviceconfig.DefaultBusinessConfig(), nil
}

type telegramMock struct{}

func (m *telegramMock) NotifyCloseIndicator(context.Context, common.UpdateRequest) error {
	return nil
}

func TestNewContractFragmentationService(t *testing.T) {
	t.Parallel()

	service := contractfragmentation.NewContractFragmentationService(
		nil,
		&customerSupplierMock{},
		&configMock{},
		&telegramMock{},
		nil,
	)

	assert.NotNil(t, service)
}

func TestService_EnrichContractFragmentations_Empty(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	service := contractfragmentation.NewContractFragmentationService(nil, nil, nil, nil, nil)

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

	customerSupplierRepo := &customerSupplierMock{
		getByBINsFunc: func(context.Context, []string) (map[string]*company.Company, error) {
			return companies, nil
		},
	}

	service := contractfragmentation.NewContractFragmentationService(
		nil,
		customerSupplierRepo,
		nil,
		nil,
		nil,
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

	customerSupplierRepo := &customerSupplierMock{
		getByBINsFunc: func(context.Context, []string) (map[string]*company.Company, error) {
			return nil, errors.New("supplier fetch error")
		},
	}

	service := contractfragmentation.NewContractFragmentationService(
		nil,
		customerSupplierRepo,
		nil,
		nil,
		nil,
	)

	_, err := service.EnrichContractFragmentations(ctx, items)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "supplier fetch error")
}
