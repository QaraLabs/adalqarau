package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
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
		return s.processContractsForPairs(
			ctx,
			cfg.CustomerSupplierPairsThreshold,
			cfg.CustomerSupplierPairsMinCount,
		)
	}); processErr != nil {
		return fmt.Errorf("process customer supplier pairs: %w", processErr)
	}

	return nil
}

func (s *Service) processContractsForPairs(
	ctx context.Context,
	threshold float64,
	minCount int,
) error {
	const op = "service.Service.processContractsForPairs"

	start := time.Now()
	if err := s.queries.ProcessPartnershipIntensityBasePairsByYear(ctx); err != nil {
		return fmt.Errorf("%s: insert base pair data by year: %w", op, err)
	}
	logger.Info(ctx, "Inserted base pair data by year",
		"op", op,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	stepStart := time.Now()
	if err := s.queries.UpdatePartnershipIntensitySupplierPercentageByYear(ctx); err != nil {
		return fmt.Errorf("%s: update supplier percentage: %w", op, err)
	}
	logger.Info(ctx, "Updated supplier percentages",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	stepStart = time.Now()
	if err := s.queries.UpdatePartnershipIntensityCustomerPercentageByYear(ctx); err != nil {
		return fmt.Errorf("%s: update customer percentage: %w", op, err)
	}
	logger.Info(ctx, "Updated customer percentages",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	stepStart = time.Now()
	err := s.queries.UpdatePartnershipIntensityHiddenByYear(
		ctx,
		db.UpdatePartnershipIntensityHiddenByYearParams{
			MinCount:  int32(minCount),
			Threshold: numeric(threshold),
		},
	)
	if err != nil {
		return fmt.Errorf("%s: update hidden flag by year: %w", op, err)
	}
	logger.Info(ctx, "Updated hidden flags by year",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	logger.Info(ctx, "Processed customer supplier pairs by year",
		"op", op,
		"threshold", threshold,
		"min_count", minCount,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	startAllTime := time.Now()
	if err = s.queries.ProcessPartnershipIntensityAllTime(ctx); err != nil {
		return fmt.Errorf("%s: insert all-time data: %w", op, err)
	}
	logger.Info(ctx, "Inserted all-time pair data",
		"op", op,
		"duration_ms", time.Since(startAllTime).Milliseconds(),
	)

	stepStart = time.Now()
	if err = s.queries.UpdatePartnershipIntensityPercentagesAllTime(ctx); err != nil {
		return fmt.Errorf("%s: update all-time percentages: %w", op, err)
	}
	logger.Info(ctx, "Updated all-time percentages",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	stepStart = time.Now()
	err = s.queries.UpdatePartnershipIntensityHiddenAllTime(
		ctx,
		db.UpdatePartnershipIntensityHiddenAllTimeParams{
			MinCount:  int32(minCount),
			Threshold: numeric(threshold),
		},
	)
	if err != nil {
		return fmt.Errorf("%s: update all-time hidden flag: %w", op, err)
	}
	logger.Info(ctx, "Updated all-time hidden flags",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	logger.Info(ctx, "Processed customer supplier pairs all time",
		"op", op,
		"threshold", threshold,
		"min_count", minCount,
		"duration_ms", time.Since(startAllTime).Milliseconds(),
	)

	logger.Info(ctx, "Completed customer supplier pairs processing",
		"op", op,
		"total_duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
