package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	telegramService "github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	telegramBotService "github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram_bot"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/dbpool"
	job_failure "github.com/QaraLabs/adalqarau/src/backend/internal/tools/job_failure"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// MaxConnectionLifetime defines the maximum lifetime for database connections.
	MaxConnectionLifetime = 30 * time.Minute
	// MaxConnectionIdleTime defines the maximum idle time for database connections.
	MaxConnectionIdleTime = 5 * time.Minute
	// DatabaseConnectTimeout defines the timeout for database connection attempts.
	DatabaseConnectTimeout = 10 * time.Second
	// ShutdownTimeout defines the timeout for graceful shutdown.
	ShutdownTimeout = 10 * time.Second
)

// parseTelegramTopicIDs parses topic IDs from config strings to telegramService.TopicIDs.
func parseTelegramTopicIDs(
	ctx context.Context,
	topics config.ConfigTelegramTopics,
) telegramService.TopicIDs {
	result := telegramService.TopicIDs{}

	if v, err := strconv.Atoi(topics.Errors); err == nil {
		result.Errors = v
	} else if topics.Errors != "" && topics.Errors != "0" {
		logger.Warnf(ctx, "Error parsing telegram errors topic ID: %v", err)
	}

	if v, err := strconv.Atoi(topics.Unloads); err == nil {
		result.Unloads = v
	} else if topics.Unloads != "" && topics.Unloads != "0" {
		logger.Warnf(ctx, "Error parsing telegram unloads topic ID: %v", err)
	}

	if v, err := strconv.Atoi(topics.UserActions); err == nil {
		result.UserActions = v
	} else if topics.UserActions != "" && topics.UserActions != "0" {
		logger.Warnf(ctx, "Error parsing telegram user_actions topic ID: %v", err)
	}

	return result
}

func main() {
	ctx := context.Background()
	cfg, err := config.LoadConfig()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	hostPort := net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	// Parse the DSN and configure timeouts
	parseConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		logger.Fatal(ctx, "Parse database config error", logger.WithError(err))
	}

	// Configure connection pool timeouts
	parseConfig.MaxConnLifetime = MaxConnectionLifetime
	parseConfig.MaxConnIdleTime = MaxConnectionIdleTime
	parseConfig.ConnConfig.ConnectTimeout = DatabaseConnectTimeout
	parseConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	if err = dbpool.ApplyEnv(parseConfig, dbpool.Options{
		MaxConns:          2,
		HealthCheckPeriod: time.Minute,
	}); err != nil {
		logger.Fatal(ctx, "Configure database pool error", logger.WithError(err))
	}

	pgxPool, err := pgxpool.NewWithConfig(ctx, parseConfig)
	if err != nil {
		logger.Fatal(ctx, "Connect to database error", logger.WithError(err))
	}
	pool := pgxPool

	// Initialize services
	chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
	if err != nil {
		logger.Error(ctx, "Error parsing telegram chat ID", logger.WithError(err))
		return
	}
	telegramAdapter := telegram.New(cfg.Telegram.Token, chatID)

	queries := db.New(pool)
	kvStore := postgreskv.NewClient(queries)

	topicIDs := parseTelegramTopicIDs(ctx, cfg.Telegram.Topics)
	telegramSvc := telegramService.New(telegramAdapter, queries, kvStore, topicIDs)
	failureRepository := job_failure.NewRepository(queries)

	// Initialize bot service
	botService := telegramBotService.New(cfg.Telegram.Token, telegramSvc, chatID, failureRepository)

	logger.Info(ctx, "Starting Telegram bot")

	// Create cancellable context for graceful shutdown
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Start bot in goroutine
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Error(ctx, "Telegram bot panicked", "panic", r)
			}
		}()
		botService.StartPolling(ctx)
	}()

	// Wait for termination signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	logger.Info(ctx, "Shutting down Telegram bot...")

	// Cancel context to stop bot polling
	cancel()

	// Give some time for graceful shutdown
	shutdownTimeout := ShutdownTimeout
	timer := time.NewTimer(shutdownTimeout)
	defer timer.Stop()

	// Close database pool
	logger.Info(ctx, "Closing database connection pool...")
	pool.Close()

	logger.Info(ctx, "Telegram bot shutdown completed")
}
