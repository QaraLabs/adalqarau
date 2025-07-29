package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/adapter/telegram"
	vaultAdapter "github.com/DACA-Project/daca-api/internal/adapter/vault"
	telegramRepo "github.com/DACA-Project/daca-api/internal/repository/telegram"
	telegramService "github.com/DACA-Project/daca-api/internal/service/telegram"
	"github.com/jackc/pgx/v5/pgxpool"
)

const telegramPollingInterval = 5 * time.Second

type Update struct {
	UpdateID      int           `json:"update_id"`
	Message       Message       `json:"message"`
	CallbackQuery CallbackQuery `json:"callback_query"`
}

type Message struct {
	MessageID int    `json:"message_id"`
	From      User   `json:"from"`
	Chat      Chat   `json:"chat"`
	Date      int64  `json:"date"`
	Text      string `json:"text"`
}

type User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

type Chat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type CallbackQuery struct {
	ID              string  `json:"id"`
	From            User    `json:"from"`
	Message         Message `json:"message"`
	Data            string  `json:"data"`
	InlineMessageID string  `json:"inline_message_id"`
}

type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

type InlineKeyboardButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data"`
	URL          string `json:"url,omitempty"`
}

type Bot struct {
	token           string
	telegramService *telegramService.Service
}

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Connect to database
	ctx := context.Background()
	hostPort := net.JoinHostPort(cfg.Database.Host, strconv.Itoa(cfg.Database.Port))
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	// Initialize repositories and services
	telegramRepository := telegramRepo.New(pool)
	chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
	if err != nil {
		log.Printf("Error parsing telegram chat ID: %v", err)
		return
	}
	telegramAdapter := telegram.New(cfg.Telegram.Token, chatID)

	// Initialize Vault client
	vaultClient, err := vaultAdapter.NewClient(cfg.Vault.Address, cfg.Vault.Token)
	if err != nil {
		log.Printf("Error creating vault client: %v", err)
		return
	}

	telegramSvc := telegramService.New(telegramAdapter, telegramRepository, vaultClient)

	bot := &Bot{
		token:           cfg.Telegram.Token,
		telegramService: telegramSvc,
	}

	log.Printf("Starting Telegram bot with token: %s", cfg.Telegram.Token[:10]+"...")

	// Start polling for updates
	bot.startPolling()
}

func (b *Bot) startPolling() {
	offset := 0
	for {
		updates, err := b.getUpdates(offset)
		if err != nil {
			log.Printf("Error getting updates: %v", err)
			time.Sleep(telegramPollingInterval)
			continue
		}

		for _, update := range updates {
			b.handleUpdate(update)
			offset = update.UpdateID + 1
		}

		time.Sleep(time.Second)
	}
}

func (b *Bot) getUpdates(offset int) ([]Update, error) {
	url := fmt.Sprintf(
		"https://api.telegram.org/bot%s/getUpdates?offset=%d&timeout=30",
		b.token,
		offset,
	)

	ctx := context.Background()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response struct {
		OK     bool     `json:"ok"`
		Result []Update `json:"result"`
	}

	if err = json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	if !response.OK {
		return nil, errors.New("telegram API error")
	}

	return response.Result, nil
}

func (b *Bot) handleUpdate(update Update) {
	// Handle callback queries (inline button presses)
	if update.CallbackQuery.ID != "" {
		b.handleCallbackQuery(update.CallbackQuery)
		return
	}

	// Handle regular messages
	if update.Message.Text == "" {
		return
	}

	text := strings.TrimSpace(update.Message.Text)
	chatID := update.Message.Chat.ID
	userID := update.Message.From.ID

	log.Printf("Received message from %d: %s", userID, text)

	// Check for /start with parameters
	if strings.HasPrefix(text, "/start") {
		b.handleStartCommand(chatID, userID, text)
		return
	}

	switch text {
	case "/help":
		b.handleHelpCommand(chatID)
	default:
		b.handleUnknownCommand(chatID)
	}
}

func (b *Bot) handleStartCommand(chatID int64, userID int64, command string) {
	// Parse command parameters
	parts := strings.Split(command, " ")

	// Check if we have parameters like /start connect
	if len(parts) > 1 && parts[1] == "connect" {
		// Handle /start connect case
		b.handleConnectCommand(chatID, userID)
		return
	}

	// Handle /start without parameters
	message := "Добро пожаловать в AdalQarau Bot!\n\n" +
		"Этот бот поможет вам получать уведомления о выгрузках данных.\n\n" +
		"Доступные команды:\n" +
		"/help - Показать справку"

	// Create inline keyboard with connect button
	keyboard := InlineKeyboardMarkup{
		InlineKeyboard: [][]InlineKeyboardButton{
			{
				{
					Text:         "Подключить Telegram к AdalQarau",
					CallbackData: "connect",
				},
			},
		},
	}

	b.sendMessageWithKeyboard(chatID, message, keyboard)
}

func (b *Bot) handleConnectCommand(chatID int64, userID int64) {
	ctx := context.Background()

	code, err := b.telegramService.GenerateConnectCode(ctx, userID)
	if err != nil {
		log.Printf("Failed to generate connect code: %v", err)
		b.sendMessage(chatID, "Произошла ошибка при генерации кода. Попробуйте позже.")
		return
	}

	message := fmt.Sprintf("Ваш код для подключения: %s\n\n"+
		"Этот код действителен в течение 5 минут.\n\n"+
		"Чтобы подключить свой аккаунт AdalQarau:\n"+
		"1. Войдите в систему AdalQarau\n"+
		"2. Перейдите в настройки профиля\n"+
		"3. Введите этот код в поле 'Код подключения Telegram'\n\n"+
		"Если вы запросите новый код, предыдущий будет отменен.", code)

	b.sendMessage(chatID, message)
}

func (b *Bot) handleHelpCommand(chatID int64) {
	message := "AdalQarau Bot - Справка\n\n" +
		"Доступные команды:\n" +
		"/start - Начать работу с ботом\n" +
		"/help - Показать эту справку\n\n" +
		"После подключения вы будете получать уведомления о:\n" +
		"- Начале обработки выгрузок\n" +
		"- Завершении выгрузок\n" +
		"- Ошибках при обработке"

	b.sendMessage(chatID, message)
}

func (b *Bot) handleUnknownCommand(chatID int64) {
	message := "Неизвестная команда. Используйте /help для получения списка доступных команд."
	b.sendMessage(chatID, message)
}

func (b *Bot) handleCallbackQuery(query CallbackQuery) {
	chatID := query.Message.Chat.ID
	userID := query.From.ID

	log.Printf("Received callback query from %d: %s", userID, query.Data)

	switch query.Data {
	case "connect":
		b.handleConnectCommand(chatID, userID)
		// Edit the original message to remove the button
		b.editMessageReplyMarkup(chatID, query.Message.MessageID, nil)
	default:
		log.Printf("Unknown callback query: %s", query.Data)
	}

	// Answer the callback query to remove the loading state
	b.answerCallbackQuery(query.ID)
}

func (b *Bot) sendMessage(chatID int64, text string) {
	b.sendMessageWithKeyboard(chatID, text, InlineKeyboardMarkup{})
}

func (b *Bot) sendMessageWithKeyboard(chatID int64, text string, keyboard InlineKeyboardMarkup) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", b.token)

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
		log.Printf("Error marshaling payload: %v", err)
		return
	}

	ctx := context.Background()
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		strings.NewReader(string(jsonPayload)),
	)
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Error sending message: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Error response from Telegram: %s", string(body))
	}
}

func (b *Bot) answerCallbackQuery(queryID string) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/answerCallbackQuery", b.token)

	payload := map[string]interface{}{
		"callback_query_id": queryID,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling callback query answer: %v", err)
		return
	}

	ctx := context.Background()
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		strings.NewReader(string(jsonPayload)),
	)
	if err != nil {
		log.Printf("Error creating callback query answer request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Error answering callback query: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Error response from Telegram callback query answer: %s", string(body))
	}
}

func (b *Bot) editMessageReplyMarkup(chatID int64, messageID int, keyboard *InlineKeyboardMarkup) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/editMessageReplyMarkup", b.token)

	payload := map[string]interface{}{
		"chat_id":    chatID,
		"message_id": messageID,
	}

	if keyboard != nil {
		payload["reply_markup"] = keyboard
	} else {
		payload["reply_markup"] = InlineKeyboardMarkup{}
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling edit message payload: %v", err)
		return
	}

	ctx := context.Background()
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		strings.NewReader(string(jsonPayload)),
	)
	if err != nil {
		log.Printf("Error creating edit message request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Error editing message: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Error response from Telegram edit message: %s", string(body))
	}
}
