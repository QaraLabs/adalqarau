package processanomalousprices

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	anomalouspricesrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/anomalous_prices"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	anomalousPrices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

func RunProcessAnomalousPricesCron(
	ctx context.Context,
	cfg *config.Config,
	txSource TxSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
) error {
	const op = "process_anomalous_prices.RunProcessAnomalousPricesCron"

	if !cfg.Cron.Jobs.ProcessAnomalousPrices.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing anomalous prices", op)
	}

	logger.Info(ctx, "Cron job started: processing anomalous prices", "op", op)

	configRepo := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	svc := anomalousPrices.NewService(
		anomalouspricesrepo.NewRepository(
			queries,
			txSource,
			func(tx pgx.Tx) anomalouspricesrepo.Queries { return queriesForTx(tx) },
		),
		configRepo,
		nil,
		nil,
		nil,
	)

	if err := svc.ProcessAnomalousPrices(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: processing anomalous prices", "op", op)

	return nil
}
