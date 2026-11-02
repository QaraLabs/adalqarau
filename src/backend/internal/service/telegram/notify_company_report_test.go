package telegram_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_NotifyCompanyReportGenerated(t *testing.T) {
	t.Parallel()

	t.Run("sends message to unloads topic", func(t *testing.T) {
		t.Parallel()

		mc := minimock.NewController(t)
		adapter := mocks.NewAdapterMock(mc)
		kvStore := mocks.NewKeyValueStoreMock(mc)

		unloadsTopic := 9
		adapter.SendMessageMock.Set(func(_ context.Context, text string, topicID *int) error {
			require.NotNil(t, topicID)
			assert.Equal(t, unloadsTopic, *topicID)
			assert.Contains(t, text, "Логин пользователя: wsehl")
			assert.Contains(t, text, "БИН: 000000000001")
			assert.Contains(t, text, "Ссылка на выгрузку: https://example.com/report.docx")
			return nil
		})

		service := telegram.New(
			slog.New(slog.DiscardHandler),
			adapter,
			telegramQueriesWithUser("wsehl", nil),
			kvStore,
			telegram.TopicIDs{Unloads: unloadsTopic},
		)

		err := service.NotifyCompanyReportGenerated(
			t.Context(),
			"wsehl",
			"000000000001",
			"https://example.com/report.docx",
		)
		require.NoError(t, err)
	})

	t.Run("returns error when adapter fails", func(t *testing.T) {
		t.Parallel()

		mc := minimock.NewController(t)
		adapter := mocks.NewAdapterMock(mc)
		kvStore := mocks.NewKeyValueStoreMock(mc)

		adapter.SendMessageMock.Return(errors.New("telegram failed"))

		service := telegram.New(slog.New(slog.DiscardHandler), adapter, nil, kvStore, telegram.TopicIDs{Unloads: 9})

		err := service.NotifyCompanyReportGenerated(
			t.Context(),
			"wsehl",
			"000000000001",
			"https://example.com/report.docx",
		)
		require.Error(t, err)
	})
}
