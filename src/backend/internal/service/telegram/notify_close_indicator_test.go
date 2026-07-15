package telegram_test

import (
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_NotifyCloseIndicator(t *testing.T) {
	t.Parallel()

	baseRequest := common.UpdateRequest{
		Login:       "testuser",
		Indicator:   export.IndicatorContractDiff,
		IndicatorID: 123,
		Status:      common.InProgress,
		CreatedAt:   time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
	}

	t.Run("sends indicator details and status to the user actions topic", func(t *testing.T) {
		t.Parallel()

		service, sent := newNotificationService(t, telegram.TopicIDs{UserActions: 8}, nil)

		err := service.NotifyCloseIndicator(t.Context(), baseRequest)

		require.NoError(t, err)
		require.NotNil(t, sent.topicID)
		assert.Equal(t, 8, *sent.topicID)
		assert.Contains(t, sent.text, "Логин пользователя: testuser")
		assert.Contains(t, sent.text, "Индикатор: Увеличение суммы договора")
		assert.Contains(t, sent.text, "ID: 123")
		assert.Contains(t, sent.text, "Статус: В работе")
		assert.NotContains(t, sent.text, "Причина:")
	})

	t.Run("includes only non-empty reasons", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name           string
			reason         *string
			expectedReason string
		}{
			{name: "present", reason: stringPtr("Duplicate entry"), expectedReason: "Причина: Duplicate entry"},
			{name: "empty", reason: stringPtr("")},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				request := baseRequest
				request.Status = common.Cancelled
				request.Reason = tt.reason
				service, sent := newNotificationService(t, telegram.TopicIDs{UserActions: 8}, nil)

				err := service.NotifyCloseIndicator(t.Context(), request)

				require.NoError(t, err)
				assert.Contains(t, sent.text, "Статус: Отменено")
				if tt.expectedReason == "" {
					assert.NotContains(t, sent.text, "Причина:")
				} else {
					assert.Contains(t, sent.text, tt.expectedReason)
				}
			})
		}
	})

	t.Run("ignores adapter errors", func(t *testing.T) {
		t.Parallel()

		adapterErr := errors.New("telegram error")
		service, sent := newNotificationService(t, telegram.TopicIDs{UserActions: 8}, adapterErr)

		err := service.NotifyCloseIndicator(t.Context(), baseRequest)

		require.NoError(t, err)
		assert.NotEmpty(t, sent.text)
	})
}
