package telegram_test

import (
	"context"
	"errors"
	"testing"

	telegramRepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/telegram"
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
		repo := mocks.NewRepositoryMock(mc)
		kvStore := mocks.NewKeyValueStoreMock(mc)

		unloadsTopic := 9
		adapter.SendMessageMock.Set(func(_ context.Context, text string, topicID *int) error {
			require.NotNil(t, topicID)
			assert.Equal(t, unloadsTopic, *topicID)
			assert.Contains(t, text, "Логин пользователя: wsehl")
			assert.Contains(t, text, "БИН: 971240017311")
			assert.Contains(t, text, "Ссылка на выгрузку: https://example.com/report.docx")
			return nil
		})
		repo.GetUserByUsernameMock.Return(&telegramRepo.User{Username: "wsehl"}, nil)

		service := telegram.New(adapter, repo, kvStore, telegram.TopicIDs{Unloads: unloadsTopic})

		err := service.NotifyCompanyReportGenerated(
			t.Context(),
			"wsehl",
			"971240017311",
			"https://example.com/report.docx",
		)
		require.NoError(t, err)
	})

	t.Run("returns error when adapter fails", func(t *testing.T) {
		t.Parallel()

		mc := minimock.NewController(t)
		adapter := mocks.NewAdapterMock(mc)
		repo := mocks.NewRepositoryMock(mc)
		kvStore := mocks.NewKeyValueStoreMock(mc)

		adapter.SendMessageMock.Return(errors.New("telegram failed"))
		repo.GetUserByUsernameMock.Optional()

		service := telegram.New(adapter, repo, kvStore, telegram.TopicIDs{Unloads: 9})

		err := service.NotifyCompanyReportGenerated(
			t.Context(),
			"wsehl",
			"971240017311",
			"https://example.com/report.docx",
		)
		require.Error(t, err)
	})
}
