package processjointbidders

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	frequentcobidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProcessFrequentCobiddersCron(
	ctx context.Context,
	cfg *config.Config,
	queries Queries,
) error {
	const op = "process_joint_bidders.RunProcessFrequentCobiddersCron"

	if !cfg.Cron.Jobs.ProcessFrequentCobiddersPairs.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing frequent cobidders", op)
	}

	logger.Info(ctx, "Cron job started: processing frequent cobidders", "op", op)

	var runErr error
	if err := processFrequentCobiddersPairs(ctx, cfg, queries); err != nil {
		runErr = errors.Join(runErr, err)
	}

	if err := processFrequentCobiddersTriples(ctx, cfg, queries); err != nil {
		runErr = errors.Join(runErr, err)
	}

	logger.Info(ctx, "Cron job completed: processing frequent cobidders", "op", op)

	if runErr != nil {
		return fmt.Errorf("%s: %w", op, runErr)
	}

	return nil
}

func RunProcessFrequentCobiddersPairsCron(
	ctx context.Context,
	cfg *config.Config,
	queries Queries,
) error {
	const op = "process_joint_bidders.RunProcessFrequentCobiddersPairsCron"

	if !cfg.Cron.Jobs.ProcessFrequentCobiddersPairs.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing frequent cobidders pairs", op)
	}

	logger.Info(ctx, "Cron job started: processing frequent cobidders pairs", "op", op)

	if err := processFrequentCobiddersPairs(ctx, cfg, queries); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: processing frequent cobidders pairs", "op", op)

	return nil
}

func RunProcessFrequentCobiddersTriplesCron(
	ctx context.Context,
	cfg *config.Config,
	queries Queries,
) error {
	const op = "process_joint_bidders.RunProcessFrequentCobiddersTriplesCron"

	if !cfg.Cron.Jobs.ProcessFrequentCobiddersTriples.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing frequent cobidders triples", op)
	}

	logger.Info(ctx, "Cron job started: processing frequent cobidders triples", "op", op)

	if err := processFrequentCobiddersTriples(ctx, cfg, queries); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: processing frequent cobidders triples", "op", op)

	return nil
}

func newFrequentCobiddersService(
	queries Queries,
) *frequentcobidders.Service {
	configRepo := serviceconfigsvc.NewService(queries)
	return frequentcobidders.NewService(
		queries,
		nil,
		configRepo,
		nil,
		nil,
	)
}

func processFrequentCobiddersPairs(
	ctx context.Context,
	_ *config.Config,
	queries Queries,
) error {
	return newFrequentCobiddersService(queries).ProcessFrequentCobidders(ctx)
}

func processFrequentCobiddersTriples(
	ctx context.Context,
	_ *config.Config,
	queries Queries,
) error {
	return newFrequentCobiddersService(queries).ProcessFrequentCobidders3(ctx)
}
