package telegrambot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
	telegramService "github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const telegramPollingInterval = 5 * time.Second
const resetFailureCommandMinParts = 2

// Service represents the Telegram bot service.
type Service struct {
	token           string
	telegramService *telegramService.Service
	adminChatID     int64
	failureResetter FailureResetter
}

// FailureResetter defines the interface for resetting job failure tracking.
type FailureResetter interface {
	ResetJob(ctx context.Context, jobName string) error
}

// New creates a new Service instance.
func New(
	token string,
	telegramService *telegramService.Service,
	adminChatID int64,
	failureResetter FailureResetter,
) *Service {
	return &Service{
		token:           token,
		telegramService: telegramService,
		adminChatID:     adminChatID,
		failureResetter: failureResetter,
	}
}

// StartPolling starts polling for Telegram updates with graceful shutdown support.
func (s *Service) StartPolling(ctx context.Context) {
	const op = "telegram_bot.Service.StartPolling"

	logger.Info(ctx, "Starting Telegram bot polling...")
	offset := 0

	for {
		if ctx.Err() != nil {
			logger.Info(ctx, "Telegram bot polling stopped due to context cancellation")
			return
		}

		updates, err := s.getUpdates(ctx, offset)
		if err != nil {
			if ctx.Err() != nil {
				logger.Info(ctx, "Telegram bot polling stopped due to context cancellation")
				return
			}
			logger.Error(ctx, "Error getting updates",
				slog.String("operation", op), logger.WithError(err))

			if waitOrStop(ctx, telegramPollingInterval) {
				return
			}
			continue
		}

		if s.processUpdates(ctx, updates, &offset) {
			return
		}

		if waitOrStop(ctx, time.Second) {
			return
		}
	}
}

// waitOrStop blocks for the given duration or returns early if the context is done.
// It returns true if the context was cancelled.
func waitOrStop(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return true
	case <-time.After(d):
		return false
	}
}

// processUpdates handles a batch of updates and advances the offset.
// It returns true if processing should stop due to context cancellation.
func (s *Service) processUpdates(ctx context.Context, updates []telegram.Update, offset *int) bool {
	for _, update := range updates {
		if ctx.Err() != nil {
			logger.Info(ctx, "Telegram bot polling stopped during update processing")
			return true
		}
		s.handleUpdate(ctx, update)
		*offset = update.UpdateID + 1
	}
	return false
}

func (s *Service) getUpdates(ctx context.Context, offset int) ([]telegram.Update, error) {
	url := fmt.Sprintf(
		"https://api.telegram.org/bot%s/getUpdates?offset=%d&timeout=30",
		s.token,
		offset,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, s.sanitizeTelegramError(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response struct {
		OK     bool              `json:"ok"`
		Result []telegram.Update `json:"result"`
	}

	if err = json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	if !response.OK {
		return nil, errors.New("telegram API error")
	}

	return response.Result, nil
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

	if strings.HasPrefix(text, "/reset_failure") {
		s.handleResetFailureCommand(ctx, chatID, text)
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

	if s.adminChatID == 0 || chatID == s.adminChatID {
		message += "\nАдмин команды:\n" +
			"/reset_failure <job_name> - Сбросить ошибки задания\n"
	}

	message += "\nПосле подключения вы будете получать уведомления о:\n" +
		"- Начале обработки выгрузок\n" +
		"- Завершении выгрузок\n" +
		"- Ошибках при обработке"

	s.sendMessage(ctx, chatID, message)
}

func (s *Service) handleResetFailureCommand(ctx context.Context, chatID int64, command string) {
	if s.failureResetter == nil {
		s.sendMessage(ctx, chatID, "Команда недоступна.")
		return
	}

	if s.adminChatID != 0 && chatID != s.adminChatID {
		s.sendMessage(ctx, chatID, "Недостаточно прав для выполнения этой команды.")
		return
	}

	parts := strings.Fields(command)
	if len(parts) < resetFailureCommandMinParts {
		s.sendMessage(ctx, chatID, "Использование: /reset_failure <job_name>")
		return
	}

	jobName := parts[1]
	if err := s.failureResetter.ResetJob(ctx, jobName); err != nil {
		logger.Error(ctx, "Failed to reset job failure tracking",
			slog.String("job", jobName),
			logger.WithError(err))
		s.sendMessage(ctx, chatID, "Не удалось сбросить состояние ошибок для задания.")
		return
	}

	s.sendMessage(ctx, chatID, fmt.Sprintf("✅ Сброшено состояние ошибок для задания: %s", jobName))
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
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", s.token)

	payload := map[string]interface{}{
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

	resp, err := http.DefaultClient.Do(req)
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
	url := fmt.Sprintf("https://api.telegram.org/bot%s/answerCallbackQuery", s.token)

	payload := map[string]interface{}{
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

	resp, err := http.DefaultClient.Do(req)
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
	url := fmt.Sprintf("https://api.telegram.org/bot%s/editMessageReplyMarkup", s.token)

	payload := map[string]interface{}{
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

	resp, err := http.DefaultClient.Do(req)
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
