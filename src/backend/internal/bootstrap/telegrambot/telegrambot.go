package telegrambot

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	bootstrappostgres "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/postgres"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	telegramrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/telegram"
	telegramservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	telegrambotservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram_bot"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	maxConnectionLifetime  = 30 * time.Minute
	maxConnectionIdleTime  = 5 * time.Minute
	databaseConnectTimeout = 10 * time.Second
	shutdownTimeout        = 10 * time.Second
)

// Run composes and serves the Telegram bot until the context is canceled.
func Run(ctx context.Context) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool, err := bootstrappostgres.Open(ctx, cfg, bootstrappostgres.Profile{
		EnvironmentPrefix: "BOT",
		MaxConns:          2,
		MaxConnLifetime:   maxConnectionLifetime,
		MaxConnIdleTime:   maxConnectionIdleTime,
		ConnectTimeout:    databaseConnectTimeout,
		HealthCheckPeriod: time.Minute,
	})
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
	if err != nil {
		return fmt.Errorf("parse Telegram chat ID: %w", err)
	}
	telegramAdapter := telegram.New(cfg.Telegram.Token, chatID)
	queries := db.New(pool)
	kvStore := postgreskv.NewClient(queries)
	topicIDs := telegramconfig.TopicIDs(ctx, cfg.Telegram.Topics)
	telegramSvc := telegramservice.New(
		telegramAdapter,
		telegramrepo.NewRepository(queries),
		kvStore,
		topicIDs,
	)
	botService := telegrambotservice.New(cfg.Telegram.Token, telegramSvc)

	logger.Info(ctx, "Starting Telegram bot")
	pollingDone := make(chan error, 1)
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				pollingDone <- fmt.Errorf("telegram bot panic: %v", recovered)
			}
		}()
		botService.StartPolling(ctx)
		pollingDone <- nil
	}()

	select {
	case pollingErr := <-pollingDone:
		if pollingErr != nil {
			return pollingErr
		}
		return fmt.Errorf("telegram bot polling stopped unexpectedly")
	case <-ctx.Done():
	}

	logger.Info(context.WithoutCancel(ctx), "Shutting down Telegram bot")
	shutdownTimer := time.NewTimer(shutdownTimeout)
	defer shutdownTimer.Stop()
	select {
	case pollingErr := <-pollingDone:
		if pollingErr != nil {
			return pollingErr
		}
		return nil
	case <-shutdownTimer.C:
		return fmt.Errorf("telegram bot shutdown exceeded %s", shutdownTimeout)
	}
}
