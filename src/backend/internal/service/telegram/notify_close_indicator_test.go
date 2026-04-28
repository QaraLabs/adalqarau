package telegram_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_NotifyCloseIndicator(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx       context.Context
		updateReq common.UpdateRequest
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) *mocks.AdapterMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful notification of close indicator",
			args: args{
				ctx: t.Context(),
				updateReq: common.UpdateRequest{
					Login:       "testuser",
					Indicator:   export.IndicatorContractDiff,
					IndicatorID: 123,
					Status:      common.Done,
					CreatedAt:   time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.AdapterMock {
				adapter := mocks.NewAdapterMock(mc)
				adapter.SendMessageMock.Return(nil)
				return adapter
			},
			wantErr: assert.NoError,
		},
		{
			name: "notification with reason",
			args: args{
				ctx: t.Context(),
				updateReq: common.UpdateRequest{
					Login:       "testuser",
					Indicator:   export.IndicatorContractDiff,
					IndicatorID: 123,
					Status:      common.Cancelled,
					CreatedAt:   time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					Reason:      lo.ToPtr("Duplicate entry"),
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.AdapterMock {
				adapter := mocks.NewAdapterMock(mc)
				adapter.SendMessageMock.Return(nil)
				return adapter
			},
			wantErr: assert.NoError,
		},
		{
			name: "telegram adapter error is ignored",
			args: args{
				ctx: t.Context(),
				updateReq: common.UpdateRequest{
					Login:       "testuser",
					Indicator:   export.IndicatorContractDiff,
					IndicatorID: 123,
					Status:      common.Done,
					CreatedAt:   time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.AdapterMock {
				adapter := mocks.NewAdapterMock(mc)
				adapter.SendMessageMock.Return(errors.New("telegram error"))
				return adapter
			},
			wantErr: assert.NoError,
		},
		{
			name: "notification with different statuses",
			args: args{
				ctx: t.Context(),
				updateReq: common.UpdateRequest{
					Login:       "testuser",
					Indicator:   export.IndicatorDumpingContracts,
					IndicatorID: 456,
					Status:      common.InProgress,
					CreatedAt:   time.Date(2023, 2, 1, 10, 30, 0, 0, time.UTC),
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.AdapterMock {
				adapter := mocks.NewAdapterMock(mc)
				adapter.SendMessageMock.Return(nil)
				return adapter
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			adapter := tt.prepare(mc)
			repo := mocks.NewRepositoryMock(mc)
			kvStore := mocks.NewKeyValueStoreMock(mc)
			service := telegram.New(adapter, repo, kvStore, telegram.TopicIDs{UserActions: 8})

			err := service.NotifyCloseIndicator(tt.args.ctx, tt.args.updateReq)

			tt.wantErr(t, err)
		})
	}
}
