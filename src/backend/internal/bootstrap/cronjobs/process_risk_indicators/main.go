package processriskindicators

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	riskindicatorsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/risk_indicators"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	riskindicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProcessRiskIndicatorsCron(
	ctx context.Context,
	cfg *config.Config,
	queries Queries,
) error {
	const op = "process_risk_indicators.RunProcessRiskIndicatorsCron"

	if !cfg.Cron.Jobs.ProcessRiskIndicators.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing risk indicators", op)
	}

	logger.Info(ctx, "Cron job started: processing risk indicators", "op", op)

	configRepo := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	svc := riskindicators.NewService(riskindicatorsrepo.NewRepository(queries), configRepo)
	results, err := svc.ProcessActiveIndicators(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	for _, result := range results {
		logger.Info(
			ctx,
			"Risk indicator processed",
			"op",
			op,
			"indicator",
			result.Indicator,
			"processed_count",
			result.ProcessedCount,
		)
	}

	logger.Info(ctx, "Cron job completed: processing risk indicators", "op", op)

	return nil
}
