package processriskindicator

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	riskindicatorsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/risk_indicators"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	duplicateplancosts "github.com/QaraLabs/adalqarau/src/backend/internal/service/duplicate_plan_costs"
	riskindicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
	roadmapsignals "github.com/QaraLabs/adalqarau/src/backend/internal/service/roadmap_signals"
	seasonalyearendspike "github.com/QaraLabs/adalqarau/src/backend/internal/service/seasonal_year_end_spike"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	unitquantityanomalies "github.com/QaraLabs/adalqarau/src/backend/internal/service/unit_quantity_anomalies"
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
	repository := riskindicatorsrepo.NewRepository(queries)
	svc := riskindicators.NewService(
		repository,
		seasonalyearendspike.NewService(repository, configRepo),
		duplicateplancosts.NewService(repository, configRepo),
		unitquantityanomalies.NewService(repository, configRepo),
		roadmapsignals.NewService(repository, configRepo),
	)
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
