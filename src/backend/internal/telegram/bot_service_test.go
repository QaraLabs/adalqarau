package telegram

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
)

func TestSetWebhook(t *testing.T) {
	t.Parallel()

	api := &botAPIFake{}
	service := NewBotService(slog.New(slog.DiscardHandler), api, nil)
	err := service.SetWebhook(t.Context(), "https://api.adalqarau.kz"+WebhookPath, "test_secret")
	if err != nil {
		t.Fatal(err)
	}
	if api.webhookURL != "https://api.adalqarau.kz"+WebhookPath || api.secret != "test_secret" {
		t.Fatalf("webhook URL = %q, secret = %q", api.webhookURL, api.secret)
	}
}

func TestSetWebhookRejectsInvalidConfiguration(t *testing.T) {
	t.Parallel()

	service := NewBotService(slog.New(slog.DiscardHandler), &botAPIFake{}, nil)
	if err := service.SetWebhook(t.Context(), "http://example.com", "test_secret"); err == nil {
		t.Fatal("SetWebhook() error = nil, want invalid URL error")
	}
	if err := service.SetWebhook(t.Context(), "https://example.com/telegram/webhook", "invalid secret"); err == nil {
		t.Fatal("SetWebhook() error = nil, want invalid secret error")
	}
}

func TestSetWebhookPropagatesAdapterError(t *testing.T) {
	t.Parallel()

	service := NewBotService(slog.New(slog.DiscardHandler), &botAPIFake{err: errors.New("Telegram unavailable")}, nil)
	err := service.SetWebhook(t.Context(), "https://api.adalqarau.kz"+WebhookPath, "test_secret")
	if err == nil {
		t.Fatal("SetWebhook() error = nil")
	}
}

func TestHandleUpdateProcessesConnectCommand(t *testing.T) {
	t.Parallel()

	generator := &connectCodeGeneratorFake{code: "123456"}
	api := &botAPIFake{}
	service := NewBotService(slog.New(slog.DiscardHandler), api, generator)
	service.HandleUpdate(t.Context(), telegram.Update{
		Message: telegram.Message{
			Text: "/start connect",
			Chat: telegram.Chat{ID: 12345},
			From: telegram.User{ID: 67890},
		},
	})

	if generator.calls != 1 || generator.telegramID != 67890 {
		t.Fatalf("generator calls = %d, Telegram ID = %d", generator.calls, generator.telegramID)
	}
	if api.messageChatID != 12345 || api.messageText == "" {
		t.Fatalf("message chat ID = %d, text = %q", api.messageChatID, api.messageText)
	}
}

type botAPIFake struct {
	err           error
	webhookURL    string
	secret        string
	messageChatID int64
	messageText   string
}

func (f *botAPIFake) SetWebhook(_ context.Context, webhookURL, secret string) error {
	f.webhookURL = webhookURL
	f.secret = secret
	return f.err
}

func (f *botAPIFake) SendMessage(
	_ context.Context,
	chatID int64,
	text string,
	_ telegram.InlineKeyboardMarkup,
) error {
	f.messageChatID = chatID
	f.messageText = text
	return f.err
}

func (f *botAPIFake) AnswerCallbackQuery(context.Context, string) error { return f.err }

func (f *botAPIFake) EditMessageReplyMarkup(
	context.Context,
	int64,
	int,
	telegram.InlineKeyboardMarkup,
) error {
	return f.err
}

type connectCodeGeneratorFake struct {
	code       string
	err        error
	calls      int
	telegramID int64
}

func (f *connectCodeGeneratorFake) GenerateConnectCode(
	_ context.Context,
	telegramID int64,
) (string, error) {
	f.calls++
	f.telegramID = telegramID
	return f.code, f.err
}
