package process_frequent_cobidders

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	frequentcobiddersrepo "github.com/DACA-Project/daca-api/internal/repository/frequent_cobidders"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	frequentcobidders "github.com/DACA-Project/daca-api/internal/service/frequent_cobidders"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func RunProcessFrequentCobiddersCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.FrequentCobiddersCronTimeout)
	defer cancel()

	frequentCobiddersRepo := frequentcobiddersrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	frequentCobiddersSvc := frequentcobidders.NewService(
		frequentCobiddersRepo,
		nil,
		configRepo,
		nil,
	)

	if !cfg.Cron.Jobs.ProcessFrequentCobidders.Enabled {
		logger.Error(ctx, "Cron job disabled: processing frequent cobidders")
		return
	}

	logger.Info(ctx, "Cron job started: processing frequent cobidders")

	// Process pairs (2 participants)
	if err := frequentCobiddersSvc.ProcessFrequentCobidders(taskCtx); err != nil {
		logger.Error(ctx, "Error processing frequent cobidders pairs", logger.WithError(err))
	}

	// Process triples (3 participants)
	if err := frequentCobiddersSvc.ProcessFrequentCobidders3(taskCtx); err != nil {
		logger.Error(ctx, "Error processing frequent cobidders triples", logger.WithError(err))
	}

	// Process quadruples (4 participants)
	if err := frequentCobiddersSvc.ProcessFrequentCobidders4(taskCtx); err != nil {
		logger.Error(ctx, "Error processing frequent cobidders quadruples", logger.WithError(err))
	}

	logger.Info(ctx, "Cron job completed: processing frequent cobidders")
}
