package jointbidders

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (s *Service) ProcessFrequentCobidders(ctx context.Context) error {
	const op = "joint_bidders.Service.ProcessFrequentCobidders"

	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	if processErr := s.processFrequentCobidders(
		ctx,
		cfg.FrequentCobiddersThreshold,
	); processErr != nil {
		return fmt.Errorf("%s: process frequent cobidders: %w", op, processErr)
	}

	return nil
}

// ProcessFrequentCobidders3 processes triples of suppliers that frequently bid together.
func (s *Service) ProcessFrequentCobidders3(ctx context.Context) error {
	const op = "joint_bidders.Service.ProcessFrequentCobidders3"

	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	if processErr := s.processFrequentCobidders3(
		ctx,
		cfg.FrequentCobiddersThreshold,
	); processErr != nil {
		return fmt.Errorf("%s: process frequent cobidders triples: %w", op, processErr)
	}

	return nil
}

func (s *Service) processFrequentCobidders(ctx context.Context, threshold float64) error {
	const op = "joint_bidders.Service.processFrequentCobidders"

	start := time.Now()
	byYear, err := s.queries.ProcessJointBiddersPairsByYear(ctx, threshold)
	if err != nil {
		return fmt.Errorf("%s: process pairs by year: %w", op, err)
	}

	logger.Info(ctx, "Processed frequent cobidders pairs by year",
		"hidden", byYear.HiddenCount,
		"upserted", byYear.UpsertedCount,
		"threshold", threshold,
		"start_year", contract.MinFinYear,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	startAllTime := time.Now()
	allTime, err := s.queries.ProcessJointBiddersPairsAllTime(ctx, threshold)
	if err != nil {
		return fmt.Errorf("%s: process pairs all time: %w", op, err)
	}

	logger.Info(ctx, "Processed frequent cobidders pairs all time",
		"hidden", allTime.HiddenCount,
		"upserted", allTime.UpsertedCount,
		"threshold", threshold,
		"duration_ms", time.Since(startAllTime).Milliseconds(),
	)

	return nil
}

func (s *Service) processFrequentCobidders3(ctx context.Context, threshold float64) error {
	const op = "joint_bidders.Service.processFrequentCobidders3"

	start := time.Now()

	steps := []struct {
		name string
		run  func(context.Context) error
	}{
		{
			name: "Step 1: Inserting base triple data by year",
			run:  func(ctx context.Context) error { return s.queries.InsertJointBiddersTriplesByYear(ctx) },
		},
		{
			name: "Step 2: Updating totals by year",
			run:  func(ctx context.Context) error { return s.queries.UpdateJointBiddersTriplesTotalsByYear(ctx) },
		},
		{
			name: "Step 2b: Updating percentages by year",
			run: func(ctx context.Context) error {
				return s.queries.UpdateJointBiddersTriplesPercentagesByYear(ctx)
			},
		},
		{
			name: "Step 3: Updating max percentage by year",
			run:  func(ctx context.Context) error { return s.queries.UpdateJointBiddersTriplesMaxPercentageByYear(ctx) },
		},
		{
			name: "Step 4: Updating hidden flag by year",
			run: func(ctx context.Context) error {
				return s.queries.UpdateJointBiddersTriplesHiddenByYear(ctx, threshold)
			},
		},
		{
			name: "Step 5: Inserting base triple data all-time",
			run:  func(ctx context.Context) error { return s.queries.InsertJointBiddersTriplesAllTime(ctx) },
		},
		{
			name: "Step 6: Updating totals all-time",
			run:  func(ctx context.Context) error { return s.queries.UpdateJointBiddersTriplesTotalsAllTime(ctx) },
		},
		{
			name: "Step 6b: Updating percentages all-time",
			run: func(ctx context.Context) error {
				return s.queries.UpdateJointBiddersTriplesPercentagesAllTime(ctx)
			},
		},
		{
			name: "Step 7: Updating max percentage all-time",
			run:  func(ctx context.Context) error { return s.queries.UpdateJointBiddersTriplesMaxPercentageAllTime(ctx) },
		},
		{
			name: "Step 8: Updating hidden flag all-time",
			run: func(ctx context.Context) error {
				return s.queries.UpdateJointBiddersTriplesHiddenAllTime(ctx, threshold)
			},
		},
	}

	for _, step := range steps {
		if err := executeJointBiddersStep(ctx, step.name, step.run); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	logger.Info(ctx, "ProcessFrequentCobidders3 completed",
		"op", op,
		"total_duration_ms", time.Since(start).Milliseconds(),
		"threshold", threshold,
	)

	return nil
}

func executeJointBiddersStep(
	ctx context.Context,
	stepName string,
	run func(context.Context) error,
) error {
	stepStart := time.Now()
	logger.Info(ctx, stepName)
	if err := run(ctx); err != nil {
		return fmt.Errorf("%s: %w", stepName, err)
	}
	logger.Info(ctx, stepName+" completed", "duration_ms", time.Since(stepStart).Milliseconds())
	return nil
}
