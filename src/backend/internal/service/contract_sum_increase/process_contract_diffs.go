package contractsumincrease

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry"
)

func (s *Service) ProcessContractDiffs(ctx context.Context) error {
	const op = "contract_sum_increase.Service.ProcessContractDiffs"

	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	retrier := retry.New(retry.Config{
		MaxRetries:    retry.DefaultMaxRetries,
		BaseDelay:     retry.DefaultBaseDelayMs,
		MaxDelay:      retry.DefaultMaxDelaySeconds,
		BackoffFactor: retry.DefaultBackoffFactor,
		OnRetry: func(n uint, err error) {
			logger.Warn(ctx, "Retrying process contract diffs",
				slog.String("operation", op),
				"attempt", n,
				"error", err.Error(),
			)
		},
	})

	if processErr := retrier.Do(ctx, func(ctx context.Context) error {
		return s.processContractDiffs(
			ctx,
			cfg.ContractDiffPercentageThreshold,
			cfg.IndicatorSumThreshold,
		)
	}); processErr != nil {
		return fmt.Errorf("process contract diffs: %w", processErr)
	}

	s.invalidateIndicatorResponseCache(ctx)

	return nil
}

func (s *Service) invalidateIndicatorResponseCache(ctx context.Context) {
	if err := s.queries.DeleteIndicatorResponseCacheByIndicator(
		ctx,
		"contract_sum_increase",
	); err != nil {
		logger.Warn(ctx, "Failed to invalidate indicator response cache",
			slog.String("indicator", "contract_sum_increase"),
			logger.WithError(err),
		)
	}
}
