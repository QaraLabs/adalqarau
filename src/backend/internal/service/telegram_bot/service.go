package telegrambot

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	// WebhookPath is the public endpoint registered with Telegram.
	WebhookPath                = "/telegram/webhook"
	_telegramAPIBaseURL        = "https://api.telegram.org"
	_telegramSecretHeader      = "X-Telegram-Bot-Api-Secret-Token"
	_telegramMaxUpdateBodySize = 1 << 20
	_telegramWebhookTimeout    = 10 * time.Second
)

var _telegramSecretPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,256}$`)

type connectCodeGenerator interface {
	GenerateConnectCode(ctx context.Context, telegramID int64) (string, error)
}

// Service represents the Telegram bot service.
type Service struct {
	token           string
	telegramService connectCodeGenerator
	apiBaseURL      string
	httpClient      *http.Client
}

// New creates a new Service instance.
func New(
	token string,
	telegramService connectCodeGenerator,
) *Service {
	return &Service{
		token:           token,
		telegramService: telegramService,
		apiBaseURL:      _telegramAPIBaseURL,
		httpClient:      http.DefaultClient,
	}
}

// SetWebhook registers the public update endpoint with Telegram.
func (s *Service) SetWebhook(ctx context.Context, webhookURL, secret string) error {
	const op = "telegram_bot.Service.SetWebhook"

	parsedURL, err := url.ParseRequestURI(webhookURL)
	if err != nil || parsedURL.Scheme != "https" || parsedURL.Host == "" ||
		parsedURL.Path != WebhookPath || parsedURL.RawQuery != "" || parsedURL.Fragment != "" {
		return fmt.Errorf("%s: webhook URL must be an absolute HTTPS URL ending in %s", op, WebhookPath)
	}
	if !_telegramSecretPattern.MatchString(secret) {
		return fmt.Errorf("%s: invalid webhook secret", op)
	}

	payload, err := json.Marshal(map[string]any{
		"url":             webhookURL,
		"secret_token":    secret,
		"allowed_updates": []string{"message", "callback_query"},
	})
	if err != nil {
		return fmt.Errorf("%s: marshal request: %w", op, err)
	}
	requestCtx, cancel := context.WithTimeout(ctx, _telegramWebhookTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(
		requestCtx,
		http.MethodPost,
		s.apiURL("setWebhook"),
		bytes.NewReader(payload),
	)
	if err != nil {
		return fmt.Errorf("%s: create request: %w", op, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s: request: %w", op, s.sanitizeTelegramError(err))
	}
	defer resp.Body.Close()

	var response struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return fmt.Errorf("%s: decode response: %w", op, err)
	}
	if resp.StatusCode != http.StatusOK || !response.OK {
		return fmt.Errorf("%s: Telegram API rejected webhook: %s", op, response.Description)
	}
	return nil
}

// WebhookHandler authenticates and handles Telegram updates.
func (s *Service) WebhookHandler(secret string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if subtle.ConstantTimeCompare(
			[]byte(r.Header.Get(_telegramSecretHeader)),
			[]byte(secret),
		) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		var update telegram.Update
		r.Body = http.MaxBytesReader(w, r.Body, _telegramMaxUpdateBodySize)
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, "invalid update", http.StatusBadRequest)
			return
		}
		s.handleUpdate(r.Context(), update)
		w.WriteHeader(http.StatusNoContent)
	})
}

func (s *Service) sanitizeTelegramError(err error) error {
	if err == nil {
		return nil
	}

	message := err.Error()
	if s.token != "" {
		message = strings.ReplaceAll(message, s.token, "<redacted>")
	}
	return errors.New(message)
}

func (s *Service) apiURL(method string) string {
	return fmt.Sprintf("%s/bot%s/%s", s.apiBaseURL, s.token, method)
}

func (s *Service) handleUpdate(ctx context.Context, update telegram.Update) {
	// Handle callback queries (inline button presses)
	if update.CallbackQuery.ID != "" {
		s.handleCallbackQuery(ctx, update.CallbackQuery)
		return
	}

	// Handle regular messages
	if update.Message.Text == "" {
		return
	}

	text := strings.TrimSpace(update.Message.Text)
	chatID := update.Message.Chat.ID
	userID := update.Message.From.ID

	logger.Info(ctx, "Received message",
		"userID", userID,
		"text", text)

	// Only process commands (messages starting with /)
	if !strings.HasPrefix(text, "/") {
		return
	}

	// Check for /start with parameters
	if strings.HasPrefix(text, "/start") {
		s.handleStartCommand(ctx, chatID, userID, text)
		return
	}

	switch text {
	case "/help":
		s.handleHelpCommand(ctx, chatID)
	default:
		s.handleUnknownCommand(ctx, chatID)
	}
}

func (s *Service) handleStartCommand(
	ctx context.Context,
	chatID int64,
	userID int64,
	command string,
) {
	// Parse command parameters
	parts := strings.Split(command, " ")

	// Check if we have parameters like /start connect
	if len(parts) > 1 && parts[1] == "connect" {
		// Handle /start connect case
		s.handleConnectCommand(ctx, chatID, userID)
		return
	}

	// Handle /start without parameters
	message := "Добро пожаловать в AdalQarau Bot!\n\n" +
		"Этот бот поможет вам получать уведомления о выгрузках данных.\n\n" +
		"Доступные команды:\n" +
		"/help - Показать справку"

	// Create inline keyboard with connect button
	keyboard := telegram.InlineKeyboardMarkup{
		InlineKeyboard: [][]telegram.InlineKeyboardButton{
			{
				{
					Text:         "Подключить Telegram к AdalQarau",
					CallbackData: "connect",
				},
			},
		},
	}

	s.sendMessageWithKeyboard(ctx, chatID, message, keyboard)
}

func (s *Service) handleConnectCommand(ctx context.Context, chatID int64, userID int64) {
	code, err := s.telegramService.GenerateConnectCode(ctx, userID)
	if err != nil {
		logger.Error(ctx, "Failed to generate connect code", logger.WithError(err))
		s.sendMessage(ctx, chatID, "Произошла ошибка при генерации кода. Попробуйте позже.")
		return
	}

	message := fmt.Sprintf("Ваш код для подключения: %s\n\n"+
		"Этот код действителен в течение 5 минут.\n\n"+
		"Чтобы подключить свой аккаунт AdalQarau:\n"+
		"1. Войдите в систему AdalQarau\n"+
		"2. Перейдите в настройки профиля\n"+
		"3. Введите этот код в поле 'Код подключения Telegram'\n\n"+
		"Если вы запросите новый код, предыдущий будет отменен.", code)

	s.sendMessage(ctx, chatID, message)
}

func (s *Service) handleHelpCommand(ctx context.Context, chatID int64) {
	message := "AdalQarau Bot - Справка\n\n" +
		"Доступные команды:\n" +
		"/start - Начать работу с ботом\n" +
		"/help - Показать эту справку\n"

	message += "\nПосле подключения вы будете получать уведомления о:\n" +
		"- Начале обработки выгрузок\n" +
		"- Завершении выгрузок\n" +
		"- Ошибках при обработке"

	s.sendMessage(ctx, chatID, message)
}

func (s *Service) handleUnknownCommand(ctx context.Context, chatID int64) {
	message := "Неизвестная команда. Используйте /help для получения списка доступных команд."
	s.sendMessage(ctx, chatID, message)
}

func (s *Service) handleCallbackQuery(ctx context.Context, query telegram.CallbackQuery) {
	chatID := query.Message.Chat.ID
	userID := query.From.ID

	logger.Info(ctx, "Received callback query",
		"userID", userID,
		"data", query.Data)

	switch query.Data {
	case "connect":
		s.handleConnectCommand(ctx, chatID, userID)
		// Edit the original message to remove the button
		s.editMessageReplyMarkup(ctx, chatID, query.Message.MessageID, nil)
	default:
		logger.Info(ctx, "Unknown callback query", "data", query.Data)
	}

	// Answer the callback query to remove the loading state
	s.answerCallbackQuery(ctx, query.ID)
}

func (s *Service) sendMessage(ctx context.Context, chatID int64, text string) {
	s.sendMessageWithKeyboard(ctx, chatID, text, telegram.InlineKeyboardMarkup{})
}

func (s *Service) sendMessageWithKeyboard(
	ctx context.Context,
	chatID int64,
	text string,
	keyboard telegram.InlineKeyboardMarkup,
) {
	url := s.apiURL("sendMessage")

	payload := map[string]any{
		"chat_id": chatID,
		"text":    text,
	}

	// Add keyboard if provided
	if len(keyboard.InlineKeyboard) > 0 {
		payload["reply_markup"] = keyboard
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		logger.Error(ctx, "Error marshaling payload", logger.WithError(err))
		return
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		strings.NewReader(string(jsonPayload)),
	)
	if err != nil {
		logger.Error(ctx, "Error creating request", logger.WithError(err))
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		logger.Error(ctx, "Error sending message", logger.WithError(err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		logger.Error(ctx, "Error response from Telegram", "response", string(body))
	}
}

func (s *Service) answerCallbackQuery(ctx context.Context, queryID string) {
	url := s.apiURL("answerCallbackQuery")

	payload := map[string]any{
		"callback_query_id": queryID,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		logger.Error(ctx, "Error marshaling callback query answer", logger.WithError(err))
		return
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		strings.NewReader(string(jsonPayload)),
	)
	if err != nil {
		logger.Error(ctx, "Error creating callback query answer request", logger.WithError(err))
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		logger.Error(ctx, "Error answering callback query", logger.WithError(err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		logger.Error(
			ctx,
			"Error response from Telegram callback query answer",
			"response",
			string(body),
		)
	}
}

func (s *Service) editMessageReplyMarkup(
	ctx context.Context,
	chatID int64,
	messageID int,
	keyboard *telegram.InlineKeyboardMarkup,
) {
	url := s.apiURL("editMessageReplyMarkup")

	payload := map[string]any{
		"chat_id":    chatID,
		"message_id": messageID,
	}

	if keyboard != nil {
		payload["reply_markup"] = keyboard
	} else {
		payload["reply_markup"] = telegram.InlineKeyboardMarkup{}
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		logger.Error(ctx, "Error marshaling edit message payload", logger.WithError(err))
		return
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		strings.NewReader(string(jsonPayload)),
	)
	if err != nil {
		logger.Error(ctx, "Error creating edit message request", logger.WithError(err))
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		logger.Error(ctx, "Error editing message", logger.WithError(err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		logger.Error(ctx, "Error response from Telegram edit message", "response", string(body))
	}
}
