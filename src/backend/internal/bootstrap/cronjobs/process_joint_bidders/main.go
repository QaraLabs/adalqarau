package processjointbidders

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	jointbiddersrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/joint_bidders"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	jointbidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func Run(
	ctx context.Context,
	cfg *config.Config,
	queries Queries,
) (bool, error) {
	const op = "process_joint_bidders.Run"

	if !cfg.Cron.Jobs.ProcessJointBidders.Enabled {
		return false, fmt.Errorf("%s: cron job disabled", op)
	}

	window, err := processingWindow(cfg)
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job started: processing joint bidders", "op", op, "processing_window", window)
	published, err := newJointBiddersService(queries).Process(ctx, time.Now().Add(window))
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}
	logger.Info(ctx, "Cron job completed: processing joint bidders", "op", op, "published", published)
	return published, nil
}

func processingWindow(cfg *config.Config) (time.Duration, error) {
	job := cfg.Cron.Jobs.ProcessJointBidders
	window, err := time.ParseDuration(job.ProcessingWindow)
	if err != nil || window <= 0 {
		return 0, fmt.Errorf("processing_window %q must be a positive duration", job.ProcessingWindow)
	}
	timeout, err := time.ParseDuration(job.Timeout)
	if err != nil || timeout <= 0 {
		return 0, fmt.Errorf("timeout %q must be a positive duration", job.Timeout)
	}
	if window >= timeout {
		return 0, fmt.Errorf("processing_window %s must be shorter than timeout %s", window, timeout)
	}
	return window, nil
}

func newJointBiddersService(queries Queries) *jointbidders.Service {
	configRepo := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	return jointbidders.NewService(jointbiddersrepo.NewRepository(queries), nil, configRepo, nil, nil)
}
