package telegram_test

import (
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_NotifyUnloadCreated(t *testing.T) {
	t.Parallel()

	unload := export.Unload{
		ID:        1,
		Author:    "testuser",
		Indicator: export.IndicatorContractDiff,
		Status:    export.UnloadStatusCreated,
	}

	t.Run("sends unload fields to the unloads topic", func(t *testing.T) {
		t.Parallel()

		service, sent := newNotificationService(t, telegram.TopicIDs{Unloads: 5}, nil)

		err := service.NotifyUnloadCreated(t.Context(), unload)

		require.NoError(t, err)
		require.NotNil(t, sent.topicID)
		assert.Equal(t, 5, *sent.topicID)
		assert.Contains(t, sent.text, "Логин пользователя: testuser")
		assert.Contains(t, sent.text, "Индикатор: Рост суммы договора после заключения")
		assert.Contains(t, sent.text, "Статус: Создана")
	})

	t.Run("wraps adapter errors", func(t *testing.T) {
		t.Parallel()

		adapterErr := errors.New("telegram error")
		service, _ := newNotificationService(t, telegram.TopicIDs{Unloads: 5}, adapterErr)

		err := service.NotifyUnloadCreated(t.Context(), unload)

		require.Error(t, err)
		assert.ErrorIs(t, err, adapterErr)
		assert.ErrorContains(t, err, "telegram.Service.NotifyUnloadCreated")
	})
}

func TestService_NotifyUnloadCompleted(t *testing.T) {
	t.Parallel()

	unload := export.Unload{
		ID:        1,
		Author:    "testuser",
		Indicator: export.IndicatorDumpingContracts,
		Status:    export.UnloadStatusCompleted,
		URL:       "https://example.com/file.xlsx",
	}

	t.Run("sends completion fields and URL to the unloads topic", func(t *testing.T) {
		t.Parallel()

		service, sent := newNotificationService(t, telegram.TopicIDs{Unloads: 5}, nil)

		err := service.NotifyUnloadCompleted(t.Context(), unload)

		require.NoError(t, err)
		require.NotNil(t, sent.topicID)
		assert.Equal(t, 5, *sent.topicID)
		assert.Contains(t, sent.text, "Логин пользователя: testuser")
		assert.Contains(t, sent.text, "Индикатор: Значительная скидка от плановой суммы")
		assert.Contains(t, sent.text, "Статус: Завершена")
		assert.Contains(t, sent.text, "Ссылка на выгрузку: https://example.com/file.xlsx")
	})

	t.Run("wraps adapter errors", func(t *testing.T) {
		t.Parallel()

		adapterErr := errors.New("telegram error")
		service, _ := newNotificationService(t, telegram.TopicIDs{Unloads: 5}, adapterErr)

		err := service.NotifyUnloadCompleted(t.Context(), unload)

		require.Error(t, err)
		assert.ErrorIs(t, err, adapterErr)
		assert.ErrorContains(t, err, "telegram.Service.NotifyUnloadCompleted")
	})
}
