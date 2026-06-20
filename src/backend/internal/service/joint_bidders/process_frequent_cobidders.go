package jointbidders

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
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
	currentYear := time.Now().UTC().Year()

	for year := contract.MinFinYear; year <= currentYear; year++ {
		stepStart := time.Now()
		row, err := s.queries.ProcessJointBiddersTriplesForYear(
			ctx,
			db.ProcessJointBiddersTriplesForYearParams{
				Threshold: threshold,
				Year:      int32(year),
			},
		)
		if err != nil {
			return fmt.Errorf("%s: process triples for year %d: %w", op, year, err)
		}

		logger.Info(ctx, "Processed frequent cobidders triples by year",
			"year", year,
			"hidden", row.HiddenCount,
			"upserted", row.UpsertedCount,
			"threshold", threshold,
			"duration_ms", time.Since(stepStart).Milliseconds(),
		)
	}

	startAllTime := time.Now()
	allTime, err := s.queries.ProcessJointBiddersTriplesAllTime(ctx, threshold)
	if err != nil {
		return fmt.Errorf("%s: process triples all time: %w", op, err)
	}

	logger.Info(ctx, "Processed frequent cobidders triples all time",
		"hidden", allTime.HiddenCount,
		"upserted", allTime.UpsertedCount,
		"threshold", threshold,
		"duration_ms", time.Since(startAllTime).Milliseconds(),
	)

	logger.Info(ctx, "ProcessFrequentCobidders3 completed",
		"op", op,
		"total_duration_ms", time.Since(start).Milliseconds(),
		"threshold", threshold,
	)

	return nil
}
