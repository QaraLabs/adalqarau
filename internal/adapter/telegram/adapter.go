package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	timeoutCtx "github.com/DACA-Project/daca-api/internal/tools/context/ctx_timeout"
	"github.com/DACA-Project/daca-api/internal/tools/retry"

	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const (
	telegramMaxRetries               = 3
	telegramBaseDelayMs              = 500
	telegramMaxDelaySeconds          = 30
	telegramBackoffFactor            = 2.0
	telegramCBRecoveryTimeoutSeconds = 30
)

type Message struct {
	ChatID          int64  `json:"chat_id"`
	Text            string `json:"text"`
	MessageThreadID *int   `json:"message_thread_id,omitempty"` // Optional, used for topics in groups
	ParseMode       string `json:"parse_mode,omitempty"`        // Optional, for formatting (Markdown, HTML)
}

type Adapter struct {
	token   string
	chatID  int64
	client  *http.Client
	retrier *retry.Retrier
}

func New(token string, chatID int64) *Adapter {
	const timeoutSeconds = 10

	// Configure retrier with circuit breaker for Telegram operations
	config := retry.DefaultConfig()
	config.MaxRetries = telegramMaxRetries
	config.BaseDelay = telegramBaseDelayMs * time.Millisecond
	config.MaxDelay = telegramMaxDelaySeconds * time.Second
	config.BackoffFactor = telegramBackoffFactor
	config.EnableCircuitBreaker = true
	config.CBRecoveryTimeout = telegramCBRecoveryTimeoutSeconds * time.Second

	telegramRetrier := retry.New(config)

	return &Adapter{
		token:  token,
		chatID: chatID,
		client: &http.Client{
			Timeout: timeoutSeconds * time.Second,
		},
		retrier: telegramRetrier,
	}
}

func (a *Adapter) GetToken() string {
	return a.token
}

func (a *Adapter) SendMessage(ctx context.Context, text string, topicID *int) error {
	return a.SendMessageWithFormat(ctx, text, topicID, "")
}

func (a *Adapter) SendMessageWithFormat(
	ctx context.Context,
	text string,
	topicID *int,
	parseMode string,
) error {
	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		return timeoutCtx.ExecuteWithTelegramTimeout(
			ctx,
			func(ctxWithTimeout context.Context) error {
				msg := Message{
					ChatID:          a.chatID,
					Text:            text,
					MessageThreadID: topicID,
					ParseMode:       parseMode,
				}

				jsonData, err := json.Marshal(msg)
				if err != nil {
					return fmt.Errorf("failed to marshal message: %w", err)
				}

				url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", a.token)
				req, err := http.NewRequestWithContext(
					ctxWithTimeout,
					http.MethodPost,
					url,
					bytes.NewBuffer(jsonData),
				)
				if err != nil {
					return fmt.Errorf("failed to create request: %w", err)
				}

				req.Header.Set("Content-Type", "application/json")

				resp, err := a.client.Do(req)
				if err != nil {
					return fmt.Errorf("failed to send message: %w", err)
				}
				defer resp.Body.Close()

				if resp.StatusCode != http.StatusOK {
					return fmt.Errorf("telegram API returned status %d", resp.StatusCode)
				}

				return nil
			},
		)
	})
	if err != nil {
		return err
	}

	logger.Info(ctx, "Telegram message sent successfully",
		logger.WithString("chat_id", strconv.FormatInt(a.chatID, 10)))

	return nil
}
