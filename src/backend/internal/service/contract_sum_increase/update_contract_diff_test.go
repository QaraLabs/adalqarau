package contractsumincrease_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	contractdiff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
)

func TestService_UpdateContractDiff(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, 6, 19, 10, 0, 0, 0, time.UTC)
	updateReq := common.UpdateRequest{
		Indicator:   export.IndicatorContractDiff,
		IndicatorID: 123,
		Status:      common.Done,
		Login:       "analyst",
		CreatedAt:   createdAt,
		Reason:      lo.ToPtr("Resolved issue"),
	}
	var gotArgs []any
	queries := db.New(contractDiffDBStub{
		execFunc: func(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
			gotArgs = args
			return pgconn.NewCommandTag("INSERT 0 1"), nil
		},
	})
	telegramService := &MockTelegramService{
		notifyCloseIndicator: func(_ context.Context, got common.UpdateRequest) error {
			assert.Equal(t, updateReq, got)
			return nil
		},
	}
	service := contractdiff.NewContractDiffService(
		contractdiffrepo.NewRepository(queries),
		&MockCustomerSupplierRepository{},
		&MockConfigRepository{},
		telegramService,
		nil,
	)

	err := service.UpdateContractDiff(t.Context(), updateReq)

	require.NoError(t, err)
	require.Len(t, gotArgs, 10)
	assert.Equal(t, int32(export.IndicatorContractDiff), gotArgs[0])
	assert.Equal(t, int32(common.Done), gotArgs[1])
	assert.Equal(t, "analyst", gotArgs[2])
	assert.Equal(t, pgtype.Timestamptz{Time: createdAt, Valid: true}, gotArgs[3])
	assert.Equal(t, lo.ToPtr("Resolved issue"), gotArgs[4])
	assert.Nil(t, gotArgs[5])
	assert.Equal(t, int64(123), gotArgs[9])
}

func TestService_UpdateContractDiff_DBError(t *testing.T) {
	t.Parallel()

	queries := db.New(contractDiffDBStub{
		execFunc: func(context.Context, string, ...any) (pgconn.CommandTag, error) {
			return pgconn.CommandTag{}, errors.New("database error")
		},
	})
	service := contractdiff.NewContractDiffService(
		contractdiffrepo.NewRepository(queries),
		&MockCustomerSupplierRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	err := service.UpdateContractDiff(t.Context(), common.UpdateRequest{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
}
