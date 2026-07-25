package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry"
)

func (s *Service) ProcessContractsForPairs(ctx context.Context) error {
	const op = "service.Service.ProcessContractsForPairs"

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
			logger.Warn(ctx, "Retrying process customer supplier pairs",
				slog.String("operation", op),
				"attempt", n,
				"error", err.Error(),
			)
		},
	})

	if processErr := retrier.Do(ctx, func(ctx context.Context) error {
		return s.repository.Process(
			ctx,
			cfg.CustomerSupplierPairsThreshold,
			cfg.CustomerSupplierPairsMinCount,
		)
	}); processErr != nil {
		return fmt.Errorf("process customer supplier pairs: %w", processErr)
	}

	s.invalidateIndicatorResponseCache(ctx)

	return nil
}

func (s *Service) invalidateIndicatorResponseCache(ctx context.Context) {
	if err := s.repository.DeleteResponseCache(ctx); err != nil {
		logger.Warn(ctx, "Failed to invalidate indicator response cache", slog.String("indicator", "partnership_intensity"), logger.WithError(err))
	}
}
