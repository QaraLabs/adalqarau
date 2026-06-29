package contractfragmentation

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry"
)

const (
	cronEntityTypeContractFragmentation     = "contract_fragmentation"
	cronEntityTypeContractFragmentationFull = "contract_fragmentation_full"
)

func (s *Service) ProcessContractFragmentations(ctx context.Context) error {
	const op = "contract_fragmentation.Service.ProcessContractFragmentations"

	cfg := serviceconfig.DefaultBusinessConfig()
	if s.configRepo != nil {
		resolvedCfg, err := s.configRepo.GetBusinessConfig(ctx)
		if err == nil {
			cfg = resolvedCfg
		}
	}

	if cfg.ContractFragmentationMonthRange <= 0 {
		cfg.ContractFragmentationMonthRange = serviceconfig.DefaultContractFragmentationMonthRange
	}

	maxID, err := s.getMaxContractID(ctx)
	if err != nil {
		return fmt.Errorf("get max contract id: %w", err)
	}

	lastID, err := s.getLastProcessedID(ctx, cronEntityTypeContractFragmentation)
	if err != nil {
		return fmt.Errorf("get last processed id: %w", err)
	}

	today := time.Now().UTC().Format("20060102")
	todayInt, _ := strconv.ParseInt(today, 10, 64)
	lastFull, err := s.getLastProcessedID(ctx, cronEntityTypeContractFragmentationFull)
	if err != nil {
		return fmt.Errorf("get last full run date: %w", err)
	}

	fullRun := lastFull != todayInt
	if !fullRun && maxID > 0 && maxID <= lastID {
		logger.Info(ctx, "Skipping contract fragmentation processing",
			slog.String("operation", op),
			"last_processed_id", lastID,
			"max_contract_id", maxID,
			"last_full_run", lastFull,
		)
		return nil
	}

	retrier := retry.New(retry.Config{
		MaxRetries:    retry.DefaultMaxRetries,
		BaseDelay:     retry.DefaultBaseDelayMs,
		MaxDelay:      retry.DefaultMaxDelaySeconds,
		BackoffFactor: retry.DefaultBackoffFactor,
		OnRetry: func(n uint, err error) {
			logger.Warn(ctx, "Retrying process contract fragmentation",
				slog.String("operation", op),
				"attempt", n,
				"error", err.Error(),
			)
		},
	})

	if processErr := retrier.Do(ctx, func(ctx context.Context) error {
		return s.processContractFragmentations(
			ctx,
			cfg.ContractFragmentationMonthRange,
			cfg.ContractFragmentationMinSum,
			cfg.ContractFragmentationMaxSum,
		)
	}); processErr != nil {
		return fmt.Errorf("process contract fragmentation: %w", processErr)
	}

	updateErr := s.updateLastProcessedID(
		ctx,
		cronEntityTypeContractFragmentation,
		maxID,
	)
	if updateErr != nil {
		return fmt.Errorf("update last processed id: %w", updateErr)
	}
	if fullRun {
		fullUpdateErr := s.updateLastProcessedID(
			ctx,
			cronEntityTypeContractFragmentationFull,
			todayInt,
		)
		if fullUpdateErr != nil {
			return fmt.Errorf("update last full run date: %w", fullUpdateErr)
		}
	}

	s.invalidateIndicatorResponseCache(ctx)

	return nil
}

func (s *Service) invalidateIndicatorResponseCache(ctx context.Context) {
	if s.queries == nil {
		return
	}
	if err := s.queries.DeleteIndicatorResponseCacheByIndicator(
		ctx,
		"contract_fragmentation",
	); err != nil {
		logger.Warn(ctx, "Failed to invalidate indicator response cache",
			slog.String("indicator", "contract_fragmentation"),
			logger.WithError(err),
		)
	}
}
