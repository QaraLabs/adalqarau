package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
)

const (
	telegramAPIBaseURL = "https://api.telegram.org"
	requestTimeout     = 10 * time.Second
	maxResponseSize    = 64 << 10
)

// BotClient implements the Telegram bot service's outbound API port.
type BotClient struct {
	token      string
	baseURL    string
	httpClient *http.Client
}

func NewBotClient(token string) *BotClient {
	return &BotClient{
		token:   token,
		baseURL: telegramAPIBaseURL,
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
	}
}

func (c *BotClient) SetWebhook(ctx context.Context, webhookURL, secret string) error {
	const op = "telegrambot.Client.SetWebhook"
	var response telegramResponse
	err := c.postJSON(ctx, "setWebhook", map[string]any{
		"url":             webhookURL,
		"secret_token":    secret,
		"allowed_updates": []string{"message", "callback_query"},
	}, &response)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if !response.OK {
		return fmt.Errorf("%s: Telegram API rejected webhook: %s", op, response.Description)
	}
	return nil
}

func (c *BotClient) SendMessage(
	ctx context.Context,
	chatID int64,
	text string,
	keyboard telegram.InlineKeyboardMarkup,
) error {
	payload := map[string]any{"chat_id": chatID, "text": text}
	if len(keyboard.InlineKeyboard) > 0 {
		payload["reply_markup"] = keyboard
	}
	if err := c.postJSON(ctx, "sendMessage", payload, nil); err != nil {
		return fmt.Errorf("telegrambot.Client.SendMessage: %w", err)
	}
	return nil
}

func (c *BotClient) AnswerCallbackQuery(ctx context.Context, queryID string) error {
	if err := c.postJSON(ctx, "answerCallbackQuery", map[string]any{
		"callback_query_id": queryID,
	}, nil); err != nil {
		return fmt.Errorf("telegrambot.Client.AnswerCallbackQuery: %w", err)
	}
	return nil
}

func (c *BotClient) EditMessageReplyMarkup(
	ctx context.Context,
	chatID int64,
	messageID int,
	keyboard telegram.InlineKeyboardMarkup,
) error {
	if err := c.postJSON(ctx, "editMessageReplyMarkup", map[string]any{
		"chat_id":      chatID,
		"message_id":   messageID,
		"reply_markup": keyboard,
	}, nil); err != nil {
		return fmt.Errorf("telegrambot.Client.EditMessageReplyMarkup: %w", err)
	}
	return nil
}

type telegramResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
}

func (c *BotClient) postJSON(ctx context.Context, method string, payload any, response any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/bot%s/%s", strings.TrimRight(c.baseURL, "/"), c.token, method),
		bytes.NewReader(data),
	)
	if err != nil {
		return fmt.Errorf("create request: %w", c.sanitizeError(err))
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", c.sanitizeError(err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if len(body) > maxResponseSize {
		return errors.New("telegram API response exceeds size limit")
	}
	if resp.StatusCode != http.StatusOK {
		responseErr := errors.New(strings.TrimSpace(string(body)))
		return fmt.Errorf(
			"telegram API returned status %d: %w",
			resp.StatusCode,
			c.sanitizeError(responseErr),
		)
	}
	if response != nil {
		if err = json.Unmarshal(body, response); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

func (c *BotClient) sanitizeError(err error) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	if c.token != "" {
		message = strings.ReplaceAll(message, c.token, "<redacted>")
	}
	return errors.New(message)
}
