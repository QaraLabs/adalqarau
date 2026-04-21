package process_joint_bidders

import (
	"context"
	"errors"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	frequentcobiddersrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/joint_bidders"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	frequentcobidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProcessFrequentCobiddersCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	if err := RunProcessFrequentCobiddersCronE(ctx, cfg, pool); err != nil {
		logger.Error(ctx, "Error processing frequent cobidders", logger.WithError(err))
	}
}

func RunProcessFrequentCobiddersCronE(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) error {
	if !cfg.Cron.Jobs.ProcessFrequentCobidders.Enabled {
		return errors.New("cron job disabled: processing frequent cobidders")
	}

	frequentCobiddersRepo := frequentcobiddersrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	frequentCobiddersSvc := frequentcobidders.NewService(
		frequentCobiddersRepo,
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(ctx, "Cron job started: processing frequent cobidders")

	var runErr error
	if err := frequentCobiddersSvc.ProcessFrequentCobidders(ctx); err != nil {
		runErr = errors.Join(runErr, err)
	}

	if err := frequentCobiddersSvc.ProcessFrequentCobidders3(ctx); err != nil {
		runErr = errors.Join(runErr, err)
	}

	logger.Info(ctx, "Cron job completed: processing frequent cobidders")

	return runErr
}
