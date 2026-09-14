package contractsumincrease_test

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	contractdiff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
)

func bigInt(value int64) *big.Int {
	return big.NewInt(value)
}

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

	service := contractdiff.NewContractDiffService(
		contractdiffrepo.NewRepository(db.New(contractDiffDBStub{})),
		&MockCustomerSupplierRepository{},
		&MockConfigRepository{},

		nil)

	assert.NotNil(t, service)
}

func TestService_GetContractDiffsByRootContractID_Success(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	rootContractID := int64(123)

	queries := db.New(contractDiffDBStub{
		queryRowFunc: func(context.Context, string, ...any) pgx.Row {
			return contractDiffRowStub{values: []any{
				int64(1),
				int64(2),
				rootContractID,
				pgtype.Numeric{Int: bigInt(25), Exp: 0, Valid: true},
				"method",
				"987654321098",
				"123456789012",
				int32(2),
				int32(1),
				int32(2024),
			}}
		},
		queryFunc: func(context.Context, string, ...any) (pgx.Rows, error) {
			return &contractDiffRowsStub{rows: [][]any{
				{
					int64(1),
					float64(100),
					float64(90),
					rootContractID,
					int64(0),
					"987654321098",
					"123456789012",
					"2024-01-01",
					"2024-01-02",
					int32(2024),
				},
			}}, nil
		},
	})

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
		contractdiffrepo.NewRepository(queries),
		customerSupplierRepo,
		&MockConfigRepository{},

		nil)

	resultDiff, resultContracts, err := service.GetContractDiffsByRootContractID(
		ctx,
		rootContractID,
	)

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

	queries := db.New(contractDiffDBStub{
		queryRowFunc: func(context.Context, string, ...any) pgx.Row {
			return contractDiffRowStub{err: errors.New("contract diff not found")}
		},
	})
	service := contractdiff.NewContractDiffService(
		contractdiffrepo.NewRepository(queries),
		&MockCustomerSupplierRepository{},
		&MockConfigRepository{},

		nil)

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
		contractdiffrepo.NewRepository(db.New(contractDiffDBStub{})),
		customerSupplierRepo,
		&MockConfigRepository{},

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
		contractdiffrepo.NewRepository(db.New(contractDiffDBStub{})),
		customerSupplierRepo,
		&MockConfigRepository{},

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
		contractdiffrepo.NewRepository(db.New(contractDiffDBStub{})),
		&MockCustomerSupplierRepository{
			getCompanyByBIN: func(_ context.Context, bin string) (*company.Company, error) {
				if bin == input.CustomerBIN {
					return nil, wantErr
				}
				return &company.Company{BIN: bin, NameRu: "Supplier"}, nil
			},
		},
		&MockConfigRepository{},
		nil,
	)

	result, err := service.EnrichSingleContractDiff(t.Context(), input)

	require.ErrorIs(t, err, wantErr)
	assert.Contains(t, err.Error(), "get customer "+input.CustomerBIN)
	assert.Equal(t, input, result)
}
