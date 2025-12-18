package telegram_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/service/telegram"
	"github.com/DACA-Project/daca-api/internal/service/telegram/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_NotifyUnloadCreated(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx    context.Context
		unload export.Unload
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) *mocks.TelegramAdapterMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful notification of unload created",
			args: args{
				ctx: t.Context(),
				unload: export.Unload{
					ID:        1,
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCreated,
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
				unload: export.Unload{
					ID:        1,
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCreated,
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
			name: "notify with different indicator types",
			args: args{
				ctx: t.Context(),
				unload: export.Unload{
					ID:        2,
					Author:    "adminuser",
					Indicator: export.IndicatorDumpingContracts,
					Status:    export.UnloadStatusCreated,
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
			service := telegram.New(adapter, repo, vaultClient, telegram.TopicIDs{Unloads: 5})

			err := service.NotifyUnloadCreated(tt.args.ctx, tt.args.unload)

			tt.wantErr(t, err)
		})
	}
}

func TestService_NotifyUnloadCompleted(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx    context.Context
		unload export.Unload
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) *mocks.TelegramAdapterMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful notification of unload completed",
			args: args{
				ctx: t.Context(),
				unload: export.Unload{
					ID:        1,
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCompleted,
					URL:       "https://example.com/file.xlsx",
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
				unload: export.Unload{
					ID:        1,
					Author:    "testuser",
					Indicator: export.IndicatorContractDiff,
					Status:    export.UnloadStatusCompleted,
					URL:       "https://example.com/file.xlsx",
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.TelegramAdapterMock {
				adapter := mocks.NewTelegramAdapterMock(mc)
				adapter.SendMessageMock.Return(errors.New("telegram error"))
				return adapter
			},
			wantErr: assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			adapter := tt.prepare(mc)
			repo := mocks.NewTelegramRepositoryMock(mc)
			vaultClient := mocks.NewVaultClientMock(mc)
			service := telegram.New(adapter, repo, vaultClient, telegram.TopicIDs{Unloads: 5})

			err := service.NotifyUnloadCompleted(tt.args.ctx, tt.args.unload)

			tt.wantErr(t, err)
		})
	}
}
