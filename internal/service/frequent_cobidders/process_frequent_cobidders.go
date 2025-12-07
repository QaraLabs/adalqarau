package frequent_cobidders

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/DACA-Project/daca-api/internal/tools/retry"
)

func (s *Service) ProcessFrequentCobidders(ctx context.Context) error {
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
			logger.Warn(ctx, "Retrying process frequent cobidders",
				"attempt", n,
				"error", err.Error(),
			)
		},
	})

	if processErr := retrier.Do(ctx, func(ctx context.Context) error {
		return s.repo.ProcessFrequentCobidders(
			ctx,
			cfg.FrequentCobiddersThreshold,
			cfg.FrequentCobiddersYearsLookback,
		)
	}); processErr != nil {
		return fmt.Errorf("process frequent cobidders: %w", processErr)
	}

	return nil
}
