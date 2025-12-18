package telegram_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/service/telegram"
	"github.com/DACA-Project/daca-api/internal/service/telegram/mocks"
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
		prepare func(mc *minimock.Controller) *mocks.TelegramAdapterMock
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
			prepare: func(mc *minimock.Controller) *mocks.TelegramAdapterMock {
				adapter := mocks.NewTelegramAdapterMock(mc)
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
			prepare: func(mc *minimock.Controller) *mocks.TelegramAdapterMock {
				adapter := mocks.NewTelegramAdapterMock(mc)
				adapter.SendMessageMock.Return(nil)
				return adapter
			},
			wantErr: assert.NoError,
		},
		{
			name: "telegram adapter error",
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
			prepare: func(mc *minimock.Controller) *mocks.TelegramAdapterMock {
				adapter := mocks.NewTelegramAdapterMock(mc)
				adapter.SendMessageMock.Return(errors.New("telegram error"))
				return adapter
			},
			wantErr: assert.Error,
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
			prepare: func(mc *minimock.Controller) *mocks.TelegramAdapterMock {
				adapter := mocks.NewTelegramAdapterMock(mc)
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
			repo := mocks.NewTelegramRepositoryMock(mc)
			vaultClient := mocks.NewVaultClientMock(mc)
			service := telegram.New(adapter, repo, vaultClient, telegram.TopicIDs{UserActions: 8})

			err := service.NotifyCloseIndicator(tt.args.ctx, tt.args.updateReq)

			tt.wantErr(t, err)
		})
	}
}
