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

	const telegramID = int64(123456789)

	t.Run("successful code generation", func(t *testing.T) {
		t.Parallel()

		kvStore := newFakeKeyValueStore()
		adapter := mocks.NewAdapterMock(minimock.NewController(t))
		service := telegram.NewService(slog.New(slog.DiscardHandler), adapter, nil, kvStore, telegram.TopicIDs{})

		code, err := service.GenerateConnectCode(t.Context(), telegramID)

		require.NoError(t, err)
		assert.Len(t, code, 6) // Should be 6-digit code
		for _, key := range []string{"telegram_code_" + code, fmt.Sprintf("telegram_user_%d", telegramID)} {
			ttl, stored := kvStore.ttl(key)
			require.True(t, stored, key)
			assert.Equal(t, 5*time.Minute, ttl)
		}
	})

	t.Run("storage error on code save", func(t *testing.T) {
		t.Parallel()

		kvStore := newFakeKeyValueStore()
		kvStore.failSet = errors.New("storage error")
		adapter := mocks.NewAdapterMock(minimock.NewController(t))
		service := telegram.NewService(slog.New(slog.DiscardHandler), adapter, nil, kvStore, telegram.TopicIDs{})

		code, err := service.GenerateConnectCode(t.Context(), telegramID)

		require.ErrorIs(t, err, kvStore.failSet)
		assert.Empty(t, code)
	})
}

func TestService_ConnectUser(t *testing.T) {
	t.Parallel()

	const (
		username   = "analyst@example.com"
		telegramID = int64(123456789)
	)

	t.Run("connects user and consumes code", func(t *testing.T) {
		t.Parallel()

		kvStore := newFakeKeyValueStore()
		repository := newFakeRepository(telegrammodel.PersistedUser{Username: username})
		adapter := mocks.NewAdapterMock(minimock.NewController(t))
		service := telegram.NewService(slog.New(slog.DiscardHandler), adapter, repository, kvStore, telegram.TopicIDs{})
		code, err := service.GenerateConnectCode(t.Context(), telegramID)
		require.NoError(t, err)

		require.NoError(t, service.ConnectUser(t.Context(), code, username))

		user, err := repository.GetUserByUsername(t.Context(), username)
		require.NoError(t, err)
		require.NotNil(t, user.TelegramID)
		assert.Equal(t, telegramID, *user.TelegramID)
		_, codeRemains := kvStore.ttl("telegram_code_" + code)
		assert.False(t, codeRemains)
		_, mappingRemains := kvStore.ttl(fmt.Sprintf("telegram_user_%d", telegramID))
		assert.False(t, mappingRemains)
		require.ErrorContains(t, service.ConnectUser(t.Context(), code, username), "invalid or expired code")
	})

	t.Run("rejects invalid code", func(t *testing.T) {
		t.Parallel()

		repository := newFakeRepository(telegrammodel.PersistedUser{Username: username})
		adapter := mocks.NewAdapterMock(minimock.NewController(t))
		service := telegram.NewService(slog.New(slog.DiscardHandler), adapter, repository, newFakeKeyValueStore(), telegram.TopicIDs{})

		err := service.ConnectUser(t.Context(), "123456", username)

		require.ErrorContains(t, err, "invalid or expired code")
		user, err := repository.GetUserByUsername(t.Context(), username)
		require.NoError(t, err)
		assert.Nil(t, user.TelegramID)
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
	repository := newFakeRepository(telegrammodel.PersistedUser{Username: username, TelegramID: new(telegramID)})
	service := telegram.NewService(
		slog.New(slog.DiscardHandler),
		adapter,
		repository,
		newFakeKeyValueStore(),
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
			service := telegram.NewService(slog.New(slog.DiscardHandler), adapter, nil, newFakeKeyValueStore(), telegram.TopicIDs{Errors: 2})

			err := service.SendNotificationToAdminChat(tt.args.ctx, tt.args.message)

			tt.wantErr(t, err)
		})
	}
}
