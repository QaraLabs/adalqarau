package contractsumincrease_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	contractdiff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
)

func TestService_GetContractDiffs(t *testing.T) {
	t.Parallel()

	filter := export.GetIndicatorFilter{
		Page:    1,
		Limit:   10,
		Regions: region.Regions{region.Astana},
	}

	queries := db.New(contractDiffDBStub{
		queryRowFunc: func(context.Context, string, ...any) pgx.Row {
			return contractDiffRowStub{values: []any{int64(1)}}
		},
		queryFunc: func(context.Context, string, ...any) (pgx.Rows, error) {
			return &contractDiffRowsStub{rows: [][]any{
				contractDiffQueryRow(
					int64(1),
					"987654321098",
					"123456789012",
					pgtype.Numeric{Int: bigInt(25), Exp: 0, Valid: true},
				),
			}}, nil
		},
	})
	customerSupplierRepo := &MockCustomerSupplierRepository{
		getCompaniesByBINs: func(_ context.Context, bins []string) (map[string]*company.Company, error) {
			result := make(map[string]*company.Company, len(bins))
			for _, bin := range bins {
				switch bin {
				case "123456789012":
					result[bin] = &company.Company{BIN: bin, NameRu: "Supplier Inc"}
				case "987654321098":
					result[bin] = &company.Company{BIN: bin, NameRu: "Customer Corp"}
				}
			}
			return result, nil
		},
	}
	service := contractdiff.NewContractDiffService(
		contractdiffrepo.NewRepository(queries),
		customerSupplierRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	gotDiffs, gotTotal, err := service.GetContractDiffs(t.Context(), filter)

	require.NoError(t, err)
	require.Len(t, gotDiffs, 1)
	assert.Equal(t, 1, gotTotal)
	assert.Equal(t, "Supplier Inc", gotDiffs[0].Supplier.NameRu)
	assert.Equal(t, "Customer Corp", gotDiffs[0].Customer.NameRu)
	assert.Equal(t, float64(25), *gotDiffs[0].ContractSumDiffPercent)
}

func TestService_GetContractDiffs_QueryError(t *testing.T) {
	t.Parallel()

	queries := db.New(contractDiffDBStub{
		queryFunc: func(context.Context, string, ...any) (pgx.Rows, error) {
			return nil, errors.New("database error")
		},
	})
	service := contractdiff.NewContractDiffService(
		contractdiffrepo.NewRepository(queries),
		&MockCustomerSupplierRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	gotDiffs, gotTotal, err := service.GetContractDiffs(t.Context(), export.GetIndicatorFilter{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
	assert.Nil(t, gotDiffs)
	assert.Zero(t, gotTotal)
}

func TestService_GetContractDiffs_CountError(t *testing.T) {
	t.Parallel()

	queries := db.New(contractDiffDBStub{
		queryFunc: func(context.Context, string, ...any) (pgx.Rows, error) {
			return &contractDiffRowsStub{rows: [][]any{}}, nil
		},
		queryRowFunc: func(context.Context, string, ...any) pgx.Row {
			return contractDiffRowStub{err: errors.New("count error")}
		},
	})
	service := contractdiff.NewContractDiffService(
		contractdiffrepo.NewRepository(queries),
		&MockCustomerSupplierRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	gotDiffs, gotTotal, err := service.GetContractDiffs(t.Context(), export.GetIndicatorFilter{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "count error")
	assert.Nil(t, gotDiffs)
	assert.Zero(t, gotTotal)
}

func TestService_GetAvailableYears(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		rows      [][]any
		queryErr  error
		wantYears []int32
		wantErr   assert.ErrorAssertionFunc
	}{
		{
			name:      "successful get available years",
			rows:      [][]any{{int32(2023)}, {int32(2022)}},
			wantYears: []int32{2023, 2022},
			wantErr:   assert.NoError,
		},
		{
			name:     "query error",
			queryErr: errors.New("database error"),
			wantErr:  assert.Error,
		},
		{
			name:      "empty years",
			rows:      [][]any{},
			wantYears: nil,
			wantErr:   assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			queries := db.New(contractDiffDBStub{
				queryFunc: func(context.Context, string, ...any) (pgx.Rows, error) {
					if tt.queryErr != nil {
						return nil, tt.queryErr
					}
					return &contractDiffRowsStub{rows: tt.rows}, nil
				},
			})
			service := contractdiff.NewContractDiffService(
				contractdiffrepo.NewRepository(queries),
				&MockCustomerSupplierRepository{},
				&MockConfigRepository{},
				&MockTelegramService{},
				nil,
			)

			years, err := service.GetAvailableYears(t.Context())

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantYears, years)
		})
	}
}

func TestService_GetAvailableFaktTradeMethods(t *testing.T) {
	t.Parallel()

	queries := db.New(contractDiffDBStub{
		queryFunc: func(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
			if !strings.Contains(query, "ref_trade_methods") {
				return nil, errors.New("unexpected query")
			}
			return &contractDiffRowsStub{rows: [][]any{{"Method1"}, {"Method2"}}}, nil
		},
	})
	service := contractdiff.NewContractDiffService(
		contractdiffrepo.NewRepository(queries),
		&MockCustomerSupplierRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	methods, err := service.GetAvailableFaktTradeMethods(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{"Method1", "Method2"}, methods)
}

func contractDiffQueryRow(
	id int64,
	customerBIN string,
	supplierBIN string,
	diff pgtype.Numeric,
) []any {
	return []any{
		id,
		int64(2),
		int64(1),
		diff,
		"method",
		customerBIN,
		supplierBIN,
		int32(2),
		pgtype.Numeric{Int: bigInt(100), Exp: 0, Valid: true},
		pgtype.Numeric{Int: bigInt(125), Exp: 0, Valid: true},
		int32(1),
		nil,
		nil,
		nil,
		"2024-01-01",
	}
}
