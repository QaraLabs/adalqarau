package minimaldumping

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry"
)

func (s *Service) ProcessMinimalDumpingContracts(ctx context.Context) error {
	const op = "minimal_dumping.Service.ProcessMinimalDumpingContracts"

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
			logger.Warn(ctx, "Retrying process minimal dumping contracts",
				slog.String("operation", op),
				"attempt", n,
				"error", err.Error(),
			)
		},
	})

	if processErr := retrier.Do(ctx, func(ctx context.Context) error {
		return s.processMinimalDumpingContracts(
			ctx,
			cfg.MinimalDumpingPercentageThreshold,
			cfg.IndicatorSumThreshold,
		)
	}); processErr != nil {
		return fmt.Errorf("process minimal dumping contracts: %w", processErr)
	}

	s.invalidateIndicatorResponseCache(ctx)

	return nil
}

func (s *Service) invalidateIndicatorResponseCache(ctx context.Context) {
	if err := s.repository.DeleteResponseCache(ctx); err != nil {
		logger.Warn(ctx, "Failed to invalidate indicator response cache",
			slog.String("indicator", "minimal_dumping"),
			logger.WithError(err),
		)
	}
}

func (s *Service) processMinimalDumpingContracts(
	ctx context.Context,
	percentageThreshold float64,
	sumThreshold float64,
) error {
	const op = "minimal_dumping.Service.processMinimalDumpingContracts"

	start := time.Now()

	hidden, upserted, err := s.repository.Process(ctx, percentageThreshold, sumThreshold)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Processed minimal dumping contracts",
		"op", op,
		"hidden", hidden,
		"upserted", upserted,
		"percentage_threshold", percentageThreshold,
		"sum_threshold", sumThreshold,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
