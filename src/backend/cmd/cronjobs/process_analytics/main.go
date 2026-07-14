package processanalytics

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	analyticssvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/analytics"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

func RunProcessAnalyticsCron(
	ctx context.Context,
	cfg *config.Config,
	txSource TxSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
) error {
	const op = "process_analytics.RunProcessAnalyticsCron"

	if !cfg.Cron.Jobs.ProcessAnalytics.Enabled {
		return fmt.Errorf("%s: cron job disabled: process analytics", op)
	}

	logger.Info(ctx, "Cron job started: process analytics", "op", op)
	businessCfg, cfgErr := serviceconfigsvc.NewService(queries).GetBusinessConfig(ctx)
	if cfgErr != nil {
		logger.Error(
			ctx,
			"Failed to load business config, using defaults",
			"op",
			op,
			logger.WithError(cfgErr),
		)
	}

	if err := analyticssvc.NewService(
		queries,
		txSource,
		func(tx pgx.Tx) analyticssvc.Queries { return queriesForTx(tx) },
	).RefreshAll(ctx, businessCfg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: process analytics", "op", op)
	return nil
}
