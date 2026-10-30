package contractsumincrease_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	contractdiff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
)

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

// rootRepository serves one contract-sum increase and its contracts.
type rootRepository struct {
	contractdiff.Repository
	diff      *analysis.ContractDiff
	contracts []contract.Contract
	err       error
}

func (r rootRepository) GetByRootID(context.Context, int64) (*analysis.ContractDiff, error) {
	return r.diff, r.err
}

func (r rootRepository) ContractsByRootID(context.Context, int64) ([]contract.Contract, error) {
	return r.contracts, nil
}

func TestService_GetContractDiffsByRootContractID_Success(t *testing.T) {
	t.Parallel()

	rootContractID := int64(123)
	customerSupplierRepo := &MockCustomerSupplierRepository{
		getCompanyByBIN: func(_ context.Context, bin string) (*company.Company, error) {
			switch bin {
			case "123456789012":
				return &company.Company{BIN: bin, NameRu: "Supplier"}, nil
			case "987654321098":
				return &company.Company{BIN: bin, NameRu: "Customer"}, nil
			default:
				return nil, nil
			}
		},
	}
	service := contractdiff.NewContractDiffService(rootRepository{
		diff: &analysis.ContractDiff{
			ID: 1, CustomerBIN: "987654321098",
			SupplierBIN: "123456789012", RegionID: 1, Year: 2024,
		},
		contracts: []contract.Contract{{ID: 1, RootID: rootContractID}},
	}, customerSupplierRepo, nil)

	resultDiff, resultContracts, err := service.GetContractDiffsByRootContractID(t.Context(), rootContractID)

	require.NoError(t, err)
	require.NotNil(t, resultDiff)
	assert.Equal(t, int64(1), resultDiff.ID)
	assert.Equal(t, "Supplier", resultDiff.Supplier.NameRu)
	assert.Equal(t, "Customer", resultDiff.Customer.NameRu)
	assert.Equal(t, int32(1), resultDiff.RegionID)
	assert.Equal(t, int32(2024), resultDiff.Year)
	require.Len(t, resultContracts, 1)
	assert.Equal(t, int64(1), resultContracts[0].ID)
}

func TestService_GetContractDiffsByRootContractID_NotFound(t *testing.T) {
	t.Parallel()

	service := contractdiff.NewContractDiffService(
		rootRepository{err: errors.New("contract diff not found")},
		&MockCustomerSupplierRepository{},
		nil,
	)

	resultDiff, resultContracts, err := service.GetContractDiffsByRootContractID(t.Context(), 123)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "contract diff not found")
	assert.Nil(t, resultDiff)
	assert.Nil(t, resultContracts)
}

func TestService_EnrichContractDiffs(t *testing.T) {
	t.Parallel()

	contractDiffs := []analysis.ContractDiff{
		{
			ID:          1,
			SupplierBIN: "123456789012",
			CustomerBIN: "987654321098",
		},
		{
			ID:          2,
			SupplierBIN: "111111111111",
			CustomerBIN: "",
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

	service := contractdiff.NewContractDiffService(
		nil,
		customerSupplierRepo,
		nil)

	result, err := service.EnrichContractDiffs(t.Context(), contractDiffs)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Supplier 1", result[0].Supplier.NameRu)
	assert.Equal(t, "Customer 1", result[0].Customer.NameRu)
	assert.Equal(t, "Supplier 2", result[1].Supplier.NameRu)
	assert.Empty(t, result[1].Customer.NameRu)
}

func TestService_EnrichSingleContractDiff(t *testing.T) {
	t.Parallel()

	contractDiff := analysis.ContractDiff{
		ID:          1,
		SupplierBIN: "123456789012",
		CustomerBIN: "987654321098",
	}

	customerSupplierRepo := &MockCustomerSupplierRepository{
		getCompanyByBIN: func(_ context.Context, bin string) (*company.Company, error) {
			switch bin {
			case "123456789012":
				return &company.Company{BIN: bin, NameRu: "Supplier"}, nil
			case "987654321098":
				return &company.Company{BIN: bin, NameRu: "Customer"}, nil
			default:
				return nil, nil
			}
		},
	}

	service := contractdiff.NewContractDiffService(
		nil,
		customerSupplierRepo,
		nil)

	result, err := service.EnrichSingleContractDiff(t.Context(), contractDiff)

	require.NoError(t, err)
	assert.Equal(t, contractDiff.ID, result.ID)
	assert.Equal(t, "Supplier", result.Supplier.NameRu)
	assert.Equal(t, "Customer", result.Customer.NameRu)
}

func TestService_EnrichSingleContractDiff_CustomerError(t *testing.T) {
	t.Parallel()

	input := analysis.ContractDiff{SupplierBIN: "123456789012", CustomerBIN: "987654321098"}
	wantErr := errors.New("company lookup failed")
	service := contractdiff.NewContractDiffService(
		nil,
		&MockCustomerSupplierRepository{
			getCompanyByBIN: func(_ context.Context, bin string) (*company.Company, error) {
				if bin == input.CustomerBIN {
					return nil, wantErr
				}
				return &company.Company{BIN: bin, NameRu: "Supplier"}, nil
			},
		},
		nil,
	)

	result, err := service.EnrichSingleContractDiff(t.Context(), input)

	require.ErrorIs(t, err, wantErr)
	assert.Contains(t, err.Error(), "get customer "+input.CustomerBIN)
	assert.Equal(t, input, result)
}
