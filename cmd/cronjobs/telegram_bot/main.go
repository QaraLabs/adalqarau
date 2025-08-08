package main

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/adapter/telegram"
	vaultAdapter "github.com/DACA-Project/daca-api/internal/adapter/vault"
	telegramRepo "github.com/DACA-Project/daca-api/internal/repository/telegram"
	telegramService "github.com/DACA-Project/daca-api/internal/service/telegram"
	telegramBotService "github.com/DACA-Project/daca-api/internal/service/telegram_bot"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	// Connect to database
	ctx := context.Background()
	// Initialize logger
	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	hostPort := net.JoinHostPort(cfg.Database.Host, strconv.Itoa(cfg.Database.Port))
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		logger.Error(ctx, "Failed to connect to database", logger.WithError(err))
		panic(err)
	}
	defer pool.Close()

	// Initialize repositories and services
	telegramRepository := telegramRepo.New(pool)
	chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
	if err != nil {
		logger.Error(ctx, "Error parsing telegram chat ID", logger.WithError(err))
		return
	}
	telegramAdapter := telegram.New(cfg.Telegram.Token, chatID)

	// Initialize Vault client
	vaultClient, err := vaultAdapter.NewClient(ctx, cfg.Vault.Address, cfg.Vault.Token)
	if err != nil {
		logger.Error(ctx, "Error creating vault client", logger.WithError(err))
		return
	}

	telegramSvc := telegramService.New(telegramAdapter, telegramRepository, vaultClient)

	// Initialize bot service
	botService := telegramBotService.New(cfg.Telegram.Token, telegramSvc)

	logger.Info(ctx, "Starting Telegram bot", "token", cfg.Telegram.Token[:10]+"...")

	// Start polling for updates
	botService.StartPolling(ctx)
}
