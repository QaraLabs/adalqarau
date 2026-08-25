package processriskindicator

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

func Run(
	ctx context.Context,
	jobConfig config.JobConfig,
	queries Queries,
	indicator string,
) error {
	const op = "process_risk_indicator.Run"

	if !jobConfig.IsEnabled() {
		return fmt.Errorf("%s: cron job disabled: processing %s", op, indicator)
	}

	logger.Info(ctx, "Cron job started: processing risk indicator", "op", op, "indicator", indicator)

	configRepo := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	svc := riskindicators.NewService(riskindicatorsrepo.NewRepository(queries), configRepo)
	result, err := svc.ProcessIndicator(ctx, indicator)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(
		ctx,
		"Cron job completed: processing risk indicator",
		"op",
		op,
		"indicator",
		result.Indicator,
		"processed_count",
		result.ProcessedCount,
	)

	return nil
}
