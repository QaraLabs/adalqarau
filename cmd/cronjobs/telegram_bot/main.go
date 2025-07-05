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
	UpdateID int     `json:"update_id"`
	Message  Message `json:"message"`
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
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DBName)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	// Initialize repositories and services
	telegramRepository := telegramRepo.New(pool)
	telegramAdapter := telegram.New(cfg.Telegram.Token, cfg.Telegram.ChatID)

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
	if update.Message.Text == "" {
		return
	}

	text := strings.TrimSpace(update.Message.Text)
	chatID := update.Message.Chat.ID
	userID := update.Message.From.ID

	log.Printf("Received message from %d: %s", userID, text)

	switch text {
	case "/start":
		b.handleStartCommand(chatID)
	case "/connect":
		b.handleConnectCommand(chatID, userID)
	case "/help":
		b.handleHelpCommand(chatID)
	default:
		b.handleUnknownCommand(chatID)
	}
}

func (b *Bot) handleStartCommand(chatID int64) {
	message := "Добро пожаловать в DACA Bot!\n\n" +
		"Этот бот поможет вам получать уведомления о выгрузках данных.\n\n" +
		"Доступные команды:\n" +
		"/connect - Подключить ваш Telegram к аккаунту DACA\n" +
		"/help - Показать справку"

	b.sendMessage(chatID, message)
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
		"Чтобы подключить свой аккаунт DACA:\n"+
		"1. Войдите в систему DACA\n"+
		"2. Перейдите в настройки профиля\n"+
		"3. Введите этот код в поле 'Код подключения Telegram'\n\n"+
		"Если вы введете /connect повторно, предыдущий код будет отменен.", code)

	b.sendMessage(chatID, message)
}

func (b *Bot) handleHelpCommand(chatID int64) {
	message := "DACA Bot - Справка\n\n" +
		"Доступные команды:\n" +
		"/start - Начать работу с ботом\n" +
		"/connect - Получить код для подключения к аккаунту DACA\n" +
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

func (b *Bot) sendMessage(chatID int64, text string) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", b.token)

	payload := map[string]interface{}{
		"chat_id": chatID,
		"text":    text,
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
