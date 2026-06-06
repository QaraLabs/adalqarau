package minimal_dumping

import (
	"context"
	"fmt"
	"log/slog"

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
		return s.repo.ProcessMinimalDumpingContracts(
			ctx,
			cfg.MinimalDumpingPercentageThreshold,
			cfg.IndicatorSumThreshold,
		)
	}); processErr != nil {
		return fmt.Errorf("process minimal dumping contracts: %w", processErr)
	}

	return nil
}
