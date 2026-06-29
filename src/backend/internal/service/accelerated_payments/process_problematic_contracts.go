package acceleratedpayments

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

func (s *Service) ProcessProblematicContracts(ctx context.Context) error {
	const op = "accelerated_payments.Service.ProcessProblematicContracts"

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
			logger.Warn(ctx, "Retrying process problematic contracts",
				slog.String("operation", op),
				"attempt", n,
				"error", err.Error(),
			)
		},
	})

	if processErr := retrier.Do(ctx, func(ctx context.Context) error {
		return s.processProblematicContracts(
			ctx,
			cfg.ProblematicContractsPaymentDays,
			cfg.IndicatorSumThreshold,
		)
	}); processErr != nil {
		return fmt.Errorf("process problematic contracts: %w", processErr)
	}

	s.invalidateIndicatorResponseCache(ctx)

	return nil
}

func (s *Service) invalidateIndicatorResponseCache(ctx context.Context) {
	if err := s.queries.DeleteIndicatorResponseCacheByIndicator(
		ctx,
		"accelerated_payments",
	); err != nil {
		logger.Warn(ctx, "Failed to invalidate indicator response cache",
			slog.String("indicator", "accelerated_payments"),
			logger.WithError(err),
		)
	}
}

func (s *Service) processProblematicContracts(
	ctx context.Context,
	paymentDays int,
	sumThreshold float64,
) error {
	const op = "accelerated_payments.Service.processProblematicContracts"

	start := time.Now()

	result, err := s.queries.ProcessProblematicContracts(ctx, db.ProcessProblematicContractsParams{
		ContractStatusID:    contractStatusID,
		ContractYearTypeID:  contractYearTypeID,
		ContractTypeID:      contractTypeID,
		SubjectTypeCustomer: subjectTypeCustomer,
		SubjectTypeSupplier: subjectTypeSupplier,
		PaymentDays:         int32(paymentDays),
		SumThreshold:        sumThreshold,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Processed problematic contracts",
		"op", op,
		"deleted", result.DeletedCount,
		"upserted", result.UpsertedCount,
		"payment_days", paymentDays,
		"sum_threshold", sumThreshold,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
