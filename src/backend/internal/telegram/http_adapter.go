package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/retry"
)

const (
	telegramMaxRetries      = 3
	telegramBaseDelayMs     = 500
	telegramMaxDelaySeconds = 30
	telegramBackoffFactor   = 2.0
)

type Message struct {
	ChatID          int64  `json:"chat_id"`
	Text            string `json:"text"`
	MessageThreadID *int   `json:"message_thread_id,omitempty"` // Optional, used for topics in groups
	ParseMode       string `json:"parse_mode,omitempty"`        // Optional, for formatting (Markdown, HTML)
}

type HTTPAdapter struct {
	logger  *slog.Logger
	token   string
	chatID  int64
	client  *http.Client
	retrier *retry.Retrier
}

func NewHTTPAdapter(logger *slog.Logger, token string, chatID int64) *HTTPAdapter {
	const timeoutSeconds = 10

	// Configure retrier with circuit breaker for Telegram operations
	config := retry.DefaultConfig()
	config.MaxRetries = telegramMaxRetries
	config.BaseDelay = telegramBaseDelayMs * time.Millisecond
	config.MaxDelay = telegramMaxDelaySeconds * time.Second
	config.BackoffFactor = telegramBackoffFactor

	telegramRetrier := retry.New(config)

	return &HTTPAdapter{
		logger: logging.Required(logger),
		token:  token,
		chatID: chatID,
		client: &http.Client{
			Timeout: timeoutSeconds * time.Second,
		},
		retrier: telegramRetrier,
	}
}

func (a *HTTPAdapter) SendMessage(ctx context.Context, text string, topicID *int) error {
	const op = "telegram.Adapter.SendMessage"
	if err := a.sendMessage(ctx, a.chatID, text, topicID, ""); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (a *HTTPAdapter) SendMessageToChat(ctx context.Context, chatID int64, text string) error {
	const op = "telegram.Adapter.SendMessageToChat"
	if err := a.sendMessage(ctx, chatID, text, nil, ""); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (a *HTTPAdapter) SendMessageWithFormat(
	ctx context.Context,
	text string,
	topicID *int,
	parseMode string,
) error {
	const op = "telegram.Adapter.SendMessageWithFormat"
	if err := a.sendMessage(ctx, a.chatID, text, topicID, parseMode); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (a *HTTPAdapter) sendMessage(
	ctx context.Context,
	chatID int64,
	text string,
	topicID *int,
	parseMode string,
) error {
	const op = "telegram.Adapter.sendMessage"
	if os.Getenv("TELEGRAM_DISABLED") == "1" {
		a.logger.InfoContext(ctx, "Telegram message skipped because TELEGRAM_DISABLED=1",
			slog.String("operation", op))
		return nil
	}

	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		msg := Message{
			ChatID:          chatID,
			Text:            text,
			MessageThreadID: topicID,
			ParseMode:       parseMode,
		}

		jsonData, err := json.Marshal(msg)
		if err != nil {
			return fmt.Errorf("%s: failed to marshal message: %w", op, err)
		}

		url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", a.token)
		req, err := http.NewRequestWithContext(
			ctx,
			http.MethodPost,
			url,
			bytes.NewBuffer(jsonData),
		)
		if err != nil {
			return fmt.Errorf("%s: failed to create request: %w", op, err)
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := a.client.Do(req)
		if err != nil {
			return fmt.Errorf("%s: failed to send message: %w", op, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("%s: telegram API returned status %d", op, resp.StatusCode)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	a.logger.InfoContext(ctx, "Telegram message sent successfully",
		slog.String("operation", op),
		slog.String("chat_id", strconv.FormatInt(chatID, 10)))

	return nil
}
