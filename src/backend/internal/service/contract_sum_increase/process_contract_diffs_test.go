package contractsumincrease_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	contractdiff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
)

func TestService_ProcessContractDiffs(t *testing.T) {
	t.Parallel()

	var gotArgs []any
	queries := db.New(contractDiffDBStub{
		queryRowFunc: func(_ context.Context, _ string, args ...any) pgx.Row {
			gotArgs = args
			return contractDiffRowStub{values: []any{int64(1), int64(2)}}
		},
	})
	configRepo := &MockConfigRepository{
		getBusinessConfig: func(context.Context) (serviceconfig.BusinessConfig, error) {
			return serviceconfig.BusinessConfig{
				ContractDiffPercentageThreshold: 10,
				IndicatorSumThreshold:           10000000,
			}, nil
		},
	}
	service := contractdiff.NewContractDiffService(
		contractdiffrepo.NewRepository(queries),
		&MockCustomerSupplierRepository{},
		configRepo,
		&MockTelegramService{},
		nil,
	)

	err := service.ProcessContractDiffs(t.Context())

	require.NoError(t, err)
	require.Len(t, gotArgs, 2)
	assert.Equal(t, float64(10000000), gotArgs[0])
	assert.Equal(t, float64(10), gotArgs[1])
}
