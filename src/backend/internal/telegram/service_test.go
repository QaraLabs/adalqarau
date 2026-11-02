package telegram_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	telegrammodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/telegram/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_GenerateConnectCode(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx        context.Context
		telegramID int64
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) *mocks.KeyValueStoreMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful code generation",
			args: args{
				ctx:        t.Context(),
				telegramID: 123456789,
			},
			prepare: func(mc *minimock.Controller) *mocks.KeyValueStoreMock {
				kvStore := mocks.NewKeyValueStoreMock(mc)
				kvStore.GetMock.Return("", nil) // Key not found
				kvStore.SetMock.Return(nil)
				return kvStore
			},
			wantErr: assert.NoError,
		},
		{
			name: "storage error on code save",
			args: args{
				ctx:        t.Context(),
				telegramID: 123456789,
			},
			prepare: func(mc *minimock.Controller) *mocks.KeyValueStoreMock {
				kvStore := mocks.NewKeyValueStoreMock(mc)
				kvStore.GetMock.Return("", nil) // Key not found
				kvStore.SetMock.Return(errors.New("storage error"))
				return kvStore
			},
			wantErr: assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			adapter := mocks.NewAdapterMock(mc)
			kvStore := tt.prepare(mc)
			service := telegram.NewService(slog.New(slog.DiscardHandler), adapter, nil, kvStore, telegram.TopicIDs{})

			code, err := service.GenerateConnectCode(tt.args.ctx, tt.args.telegramID)

			tt.wantErr(t, err)
			if err == nil {
				assert.NotEmpty(t, code)
				assert.Len(t, code, 6) // Should be 6-digit code
			}
		})
	}
}

func TestService_ConnectUser(t *testing.T) {
	t.Parallel()

	const (
		code       = "123456"
		username   = "analyst@example.com"
		telegramID = int64(123456789)
	)

	t.Run("connects user and consumes code", func(t *testing.T) {
		t.Parallel()

		mc := minimock.NewController(t)
		kvStore := mocks.NewKeyValueStoreMock(mc)
		connectCode := fmt.Sprintf(
			`{"code":%q,"telegram_id":%d,"expires_at":%q}`,
			code,
			telegramID,
			time.Now().Add(time.Minute).Format(time.RFC3339Nano),
		)
		kvStore.GetMock.Expect(t.Context(), "telegram_code_"+code).Return(connectCode, nil)

		deletedKeys := make(map[string]bool)
		kvStore.DeleteMock.Set(func(_ context.Context, key string) error {
			deletedKeys[key] = true
			return nil
		})

		repository := mocks.NewRepositoryMock(mc)
		repository.GetUserByUsernameMock.Expect(t.Context(), username).Return(
			&telegrammodel.PersistedUser{Username: username},
			nil,
		)
		repository.UpdateUserTelegramIDMock.Expect(t.Context(), username, telegramID).Return(nil)

		service := telegram.NewService(slog.New(slog.DiscardHandler), mocks.NewAdapterMock(mc), repository, kvStore, telegram.TopicIDs{})

		err := service.ConnectUser(t.Context(), code, username)

		require.NoError(t, err)
		assert.True(t, deletedKeys["telegram_code_"+code])
		assert.True(t, deletedKeys[fmt.Sprintf("telegram_user_%d", telegramID)])
	})

	t.Run("rejects invalid code", func(t *testing.T) {
		t.Parallel()

		mc := minimock.NewController(t)
		kvStore := mocks.NewKeyValueStoreMock(mc)
		kvStore.GetMock.Expect(t.Context(), "telegram_code_"+code).Return("", nil)
		service := telegram.NewService(
			slog.New(slog.DiscardHandler),
			mocks.NewAdapterMock(mc),
			mocks.NewRepositoryMock(mc),
			kvStore,
			telegram.TopicIDs{},
		)

		err := service.ConnectUser(t.Context(), code, username)

		require.ErrorContains(t, err, "invalid or expired code")
	})
}

func TestService_SendNotificationToUser(t *testing.T) {
	t.Parallel()

	const (
		username   = "analyst@example.com"
		message    = "report is ready"
		telegramID = int64(123456789)
	)
	mc := minimock.NewController(t)
	adapter := mocks.NewAdapterMock(mc)
	adapter.SendMessageToChatMock.Set(func(
		_ context.Context,
		chatID int64,
		text string,
	) error {
		require.Equal(t, telegramID, chatID)
		require.Equal(t, message, text)
		return nil
	})
	repository := mocks.NewRepositoryMock(mc)
	repository.GetUserByUsernameMock.Expect(t.Context(), username).Return(
		&telegrammodel.PersistedUser{Username: username, TelegramID: new(telegramID)},
		nil,
	)
	service := telegram.NewService(
		slog.New(slog.DiscardHandler),
		adapter,
		repository,
		mocks.NewKeyValueStoreMock(mc),
		telegram.TopicIDs{},
	)

	err := service.SendNotificationToUser(t.Context(), username, message)

	require.NoError(t, err)
}

func TestService_SendNotificationToAdminChat(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx     context.Context
		message string
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) *mocks.AdapterMock
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful admin notification",
			args: args{
				ctx:     t.Context(),
				message: "Admin notification test",
			},
			prepare: func(mc *minimock.Controller) *mocks.AdapterMock {
				adapter := mocks.NewAdapterMock(mc)
				adapter.SendMessageWithFormatMock.Return(nil)
				return adapter
			},
			wantErr: assert.NoError,
		},
		{
			name: "telegram error on admin notification",
			args: args{
				ctx:     t.Context(),
				message: "Admin notification test",
			},
			prepare: func(mc *minimock.Controller) *mocks.AdapterMock {
				adapter := mocks.NewAdapterMock(mc)
				adapter.SendMessageWithFormatMock.Return(errors.New("telegram error"))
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
			kvStore := mocks.NewKeyValueStoreMock(mc)
			service := telegram.NewService(slog.New(slog.DiscardHandler), adapter, nil, kvStore, telegram.TopicIDs{Errors: 2})

			err := service.SendNotificationToAdminChat(tt.args.ctx, tt.args.message)

			tt.wantErr(t, err)
		})
	}
}
