package telegram_test

import (
	"context"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram/mocks"
	"github.com/gojuno/minimock/v3"
)

type capturedNotification struct {
	text    string
	topicID *int
}

func newNotificationService(
	t *testing.T,
	topics telegram.TopicIDs,
	sendErr error,
) (*telegram.Service, *capturedNotification) {
	t.Helper()

	mc := minimock.NewController(t)
	adapter := mocks.NewAdapterMock(mc)
	kvStore := mocks.NewKeyValueStoreMock(mc)
	captured := &capturedNotification{}
	adapter.SendMessageMock.Set(func(_ context.Context, text string, topicID *int) error {
		captured.text = text
		if topicID != nil {
			topic := *topicID
			captured.topicID = &topic
		}
		return sendErr
	})

	return telegram.New(adapter, nil, kvStore, topics), captured
}

func stringPtr(value string) *string {
	return &value
}
