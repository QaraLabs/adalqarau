package internal

import (
	"context"
	"strconv"
	"time"

	"github.com/DACA-Project/daca/src/backend/config"
	"github.com/DACA-Project/daca/src/backend/internal/adapter/telegram"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/job_failure"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

const (
	// jobFailureSummaryInterval is the interval for sending failure summaries.
	jobFailureSummaryInterval = 2 * time.Hour
	// jobFailureMaxCount is the maximum number of failures before dead-lettering.
	jobFailureMaxCount = 5
)

// NewFailureTracker creates a new failure tracker with Telegram notifications.
func NewFailureTracker(
	ctx context.Context,
	cfg *config.Config,
	pool *database.Pool,
) *job_failure.FailureTracker {
	var telegramAdapter *telegram.Adapter

	if cfg.Telegram.ChatId != "" {
		chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
		if err != nil {
			logger.Error(ctx, "Invalid Telegram chat ID format",
				logger.WithString("chat_id", cfg.Telegram.ChatId),
				logger.WithError(err))
		} else {
			telegramAdapter = telegram.New(cfg.Telegram.Token, chatID)
			logger.Info(ctx, "Telegram adapter initialized for job failure notifications")
		}
	} else {
		logger.Warn(ctx, "Telegram admin chat ID not configured, job failure notifications will only be logged")
	}

	trackerCfg := &job_failure.Config{
		TelegramAdapter: telegramAdapter,
		SummaryInterval: jobFailureSummaryInterval,
		MaxFailureCount: jobFailureMaxCount,
		Pool:            pool.Unwrap(),
	}

	tracker := job_failure.NewFailureTracker(trackerCfg)

	if err := tracker.LoadStateFromDB(ctx); err != nil {
		logger.Error(ctx, "Failed to load job failure state from database",
			logger.WithError(err))
	}

	logger.Info(ctx, "Job failure tracker initialized with persistence",
		logger.WithString("summary_interval", trackerCfg.SummaryInterval.String()),
		logger.WithInt("max_failure_count", trackerCfg.MaxFailureCount))

	return tracker
}
