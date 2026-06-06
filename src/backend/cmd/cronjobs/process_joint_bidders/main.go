package process_joint_bidders

import (
	"context"
	"errors"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	frequentcobiddersrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/joint_bidders"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	frequentcobidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunProcessFrequentCobiddersCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	if !cfg.Cron.Jobs.ProcessFrequentCobiddersPairs.Enabled {
		return errors.New("cron job disabled: processing frequent cobidders")
	}

	logger.Info(ctx, "Cron job started: processing frequent cobidders")

	var runErr error
	if err := processFrequentCobiddersPairs(ctx, cfg, pool); err != nil {
		runErr = errors.Join(runErr, err)
	}

	if err := processFrequentCobiddersTriples(ctx, cfg, pool); err != nil {
		runErr = errors.Join(runErr, err)
	}

	logger.Info(ctx, "Cron job completed: processing frequent cobidders")

	return runErr
}

func RunProcessFrequentCobiddersPairsCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	if !cfg.Cron.Jobs.ProcessFrequentCobiddersPairs.Enabled {
		return errors.New("cron job disabled: processing frequent cobidders pairs")
	}

	logger.Info(ctx, "Cron job started: processing frequent cobidders pairs")

	if err := processFrequentCobiddersPairs(ctx, cfg, pool); err != nil {
		return err
	}

	logger.Info(ctx, "Cron job completed: processing frequent cobidders pairs")

	return nil
}

func RunProcessFrequentCobiddersTriplesCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	if !cfg.Cron.Jobs.ProcessFrequentCobiddersTriples.Enabled {
		return errors.New("cron job disabled: processing frequent cobidders triples")
	}

	logger.Info(ctx, "Cron job started: processing frequent cobidders triples")

	if err := processFrequentCobiddersTriples(ctx, cfg, pool); err != nil {
		return err
	}

	logger.Info(ctx, "Cron job completed: processing frequent cobidders triples")

	return nil
}

func newFrequentCobiddersService(
	pool *pgxpool.Pool,
) *frequentcobidders.Service {
	frequentCobiddersRepo := frequentcobiddersrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	return frequentcobidders.NewService(
		frequentCobiddersRepo,
		nil,
		configRepo,
		nil,
		nil,
	)
}

func processFrequentCobiddersPairs(
	ctx context.Context,
	_ *config.Config,
	pool *pgxpool.Pool,
) error {
	return newFrequentCobiddersService(pool).ProcessFrequentCobidders(ctx)
}

func processFrequentCobiddersTriples(
	ctx context.Context,
	_ *config.Config,
	pool *pgxpool.Pool,
) error {
	return newFrequentCobiddersService(pool).ProcessFrequentCobidders3(ctx)
}
