package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
)

const (
	// WebhookPath is the public endpoint registered with Telegram.
	WebhookPath = "/telegram/webhook"
)

var _telegramSecretPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,256}$`)

type connectCodeGenerator interface {
	GenerateConnectCode(ctx context.Context, telegramID int64) (string, error)
}

// BotAPI is the outbound port used by the bot command service.
type BotAPI interface {
	SetWebhook(ctx context.Context, webhookURL, secret string) error
	SendMessage(
		ctx context.Context,
		chatID int64,
		text string,
		keyboard telegram.InlineKeyboardMarkup,
	) error
	AnswerCallbackQuery(ctx context.Context, queryID string) error
	EditMessageReplyMarkup(
		ctx context.Context,
		chatID int64,
		messageID int,
		keyboard telegram.InlineKeyboardMarkup,
	) error
}

// BotService represents the Telegram bot service.
type BotService struct {
	logger          *slog.Logger
	botAPI          BotAPI
	telegramService connectCodeGenerator
}

// NewBotService creates a new BotService instance.
func NewBotService(
	logger *slog.Logger,
	botAPI BotAPI,
	telegramService connectCodeGenerator,
) *BotService {
	return &BotService{
		logger:          logging.Required(logger),
		botAPI:          botAPI,
		telegramService: telegramService,
	}
}

// SetWebhook registers the public update endpoint with Telegram.
func (s *BotService) SetWebhook(ctx context.Context, webhookURL, secret string) error {
	const op = "telegram_bot.Service.SetWebhook"

	parsedURL, err := url.ParseRequestURI(webhookURL)
	if err != nil || parsedURL.Scheme != "https" || parsedURL.Host == "" ||
		parsedURL.Path != WebhookPath || parsedURL.RawQuery != "" || parsedURL.Fragment != "" {
		return fmt.Errorf("%s: webhook URL must be an absolute HTTPS URL ending in %s", op, WebhookPath)
	}
	if !_telegramSecretPattern.MatchString(secret) {
		return fmt.Errorf("%s: invalid webhook secret", op)
	}

	if s.botAPI == nil {
		return fmt.Errorf("%s: Telegram API is unavailable", op)
	}
	if err = s.botAPI.SetWebhook(ctx, webhookURL, secret); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// HandleUpdate processes an authenticated update delivered by the inbound adapter.
func (s *BotService) HandleUpdate(ctx context.Context, update telegram.Update) {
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

	s.logger.InfoContext(ctx, "Received message",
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

func (s *BotService) handleStartCommand(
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

func (s *BotService) handleConnectCommand(ctx context.Context, chatID int64, userID int64) {
	code, err := s.telegramService.GenerateConnectCode(ctx, userID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to generate connect code", logging.WithError(err))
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

func (s *BotService) handleHelpCommand(ctx context.Context, chatID int64) {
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

func (s *BotService) handleUnknownCommand(ctx context.Context, chatID int64) {
	message := "Неизвестная команда. Используйте /help для получения списка доступных команд."
	s.sendMessage(ctx, chatID, message)
}

func (s *BotService) handleCallbackQuery(ctx context.Context, query telegram.CallbackQuery) {
	chatID := query.Message.Chat.ID
	userID := query.From.ID

	s.logger.InfoContext(ctx, "Received callback query",
		"userID", userID,
		"data", query.Data)

	switch query.Data {
	case "connect":
		s.handleConnectCommand(ctx, chatID, userID)
		// Edit the original message to remove the button
		s.editMessageReplyMarkup(ctx, chatID, query.Message.MessageID, telegram.InlineKeyboardMarkup{})
	default:
		s.logger.InfoContext(ctx, "Unknown callback query", "data", query.Data)
	}

	// Answer the callback query to remove the loading state
	s.answerCallbackQuery(ctx, query.ID)
}

func (s *BotService) sendMessage(ctx context.Context, chatID int64, text string) {
	s.sendMessageWithKeyboard(ctx, chatID, text, telegram.InlineKeyboardMarkup{})
}

func (s *BotService) sendMessageWithKeyboard(
	ctx context.Context,
	chatID int64,
	text string,
	keyboard telegram.InlineKeyboardMarkup,
) {
	if s.botAPI == nil {
		s.logger.ErrorContext(ctx, "Telegram API is unavailable")
		return
	}
	if err := s.botAPI.SendMessage(ctx, chatID, text, keyboard); err != nil {
		s.logger.ErrorContext(ctx, "Error sending message", logging.WithError(err))
	}
}

func (s *BotService) answerCallbackQuery(ctx context.Context, queryID string) {
	if s.botAPI == nil {
		s.logger.ErrorContext(ctx, "Telegram API is unavailable")
		return
	}
	if err := s.botAPI.AnswerCallbackQuery(ctx, queryID); err != nil {
		s.logger.ErrorContext(ctx, "Error answering callback query", logging.WithError(err))
	}
}

func (s *BotService) editMessageReplyMarkup(
	ctx context.Context,
	chatID int64,
	messageID int,
	keyboard telegram.InlineKeyboardMarkup,
) {
	if s.botAPI == nil {
		s.logger.ErrorContext(ctx, "Telegram API is unavailable")
		return
	}
	if err := s.botAPI.EditMessageReplyMarkup(ctx, chatID, messageID, keyboard); err != nil {
		s.logger.ErrorContext(ctx, "Error editing message", logging.WithError(err))
	}
}
