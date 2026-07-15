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

type fragmentationRunPlan struct {
	config   serviceconfig.BusinessConfig
	maxID    int64
	lastID   int64
	lastFull int64
	today    int64
	fullRun  bool
	skip     bool
}

func (s *Service) ProcessContractFragmentations(ctx context.Context) error {
	plan, err := s.planFragmentationRun(ctx, time.Now())
	if err != nil {
		return err
	}
	if plan.skip {
		logSkippedFragmentationRun(ctx, plan)
		return nil
	}
	if err = s.runFragmentationWithRetry(ctx, plan.config); err != nil {
		return err
	}
	if err = s.commitFragmentationCheckpoints(ctx, plan); err != nil {
		return err
	}
	s.invalidateIndicatorResponseCache(ctx)
	return nil
}

func (s *Service) planFragmentationRun(
	ctx context.Context,
	now time.Time,
) (fragmentationRunPlan, error) {
	cfg := serviceconfig.DefaultBusinessConfig()
	if s.configRepo != nil {
		if resolved, err := s.configRepo.GetBusinessConfig(ctx); err == nil {
			cfg = resolved
		}
	}
	if cfg.ContractFragmentationMonthRange <= 0 {
		cfg.ContractFragmentationMonthRange = serviceconfig.DefaultContractFragmentationMonthRange
	}

	maxID, err := s.getMaxContractID(ctx)
	if err != nil {
		return fragmentationRunPlan{}, fmt.Errorf("get max contract id: %w", err)
	}
	lastID, err := s.getLastProcessedID(ctx, cronEntityTypeContractFragmentation)
	if err != nil {
		return fragmentationRunPlan{}, fmt.Errorf("get last processed id: %w", err)
	}
	today, _ := strconv.ParseInt(now.UTC().Format("20060102"), 10, 64)
	lastFull, err := s.getLastProcessedID(ctx, cronEntityTypeContractFragmentationFull)
	if err != nil {
		return fragmentationRunPlan{}, fmt.Errorf("get last full run date: %w", err)
	}
	fullRun := lastFull != today
	return fragmentationRunPlan{
		config: cfg, maxID: maxID, lastID: lastID, lastFull: lastFull,
		today: today, fullRun: fullRun, skip: !fullRun && maxID > 0 && maxID <= lastID,
	}, nil
}

func (s *Service) runFragmentationWithRetry(
	ctx context.Context,
	cfg serviceconfig.BusinessConfig,
) error {
	const op = "contract_fragmentation.Service.ProcessContractFragmentations"
	retrier := retry.New(retry.Config{
		MaxRetries:    retry.DefaultMaxRetries,
		BaseDelay:     retry.DefaultBaseDelayMs,
		MaxDelay:      retry.DefaultMaxDelaySeconds,
		BackoffFactor: retry.DefaultBackoffFactor,
		OnRetry: func(n uint, err error) {
			logger.Warn(ctx, "Retrying process contract fragmentation",
				slog.String("operation", op), "attempt", n, "error", err.Error())
		},
	})
	if err := retrier.Do(ctx, func(ctx context.Context) error {
		return s.processContractFragmentations(ctx, cfg.ContractFragmentationMonthRange,
			cfg.ContractFragmentationMinSum, cfg.ContractFragmentationMaxSum)
	}); err != nil {
		return fmt.Errorf("process contract fragmentation: %w", err)
	}
	return nil
}

func (s *Service) commitFragmentationCheckpoints(
	ctx context.Context,
	plan fragmentationRunPlan,
) error {
	if err := s.updateLastProcessedID(ctx, cronEntityTypeContractFragmentation, plan.maxID); err != nil {
		return fmt.Errorf("update last processed id: %w", err)
	}
	if plan.fullRun {
		if err := s.updateLastProcessedID(ctx, cronEntityTypeContractFragmentationFull, plan.today); err != nil {
			return fmt.Errorf("update last full run date: %w", err)
		}
	}
	return nil
}

func logSkippedFragmentationRun(ctx context.Context, plan fragmentationRunPlan) {
	logger.Info(ctx, "Skipping contract fragmentation processing",
		slog.String("operation", "contract_fragmentation.Service.ProcessContractFragmentations"),
		"last_processed_id", plan.lastID,
		"max_contract_id", plan.maxID,
		"last_full_run", plan.lastFull,
	)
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
