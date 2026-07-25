package partnershipintensity

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (r *Repository) DeleteResponseCache(ctx context.Context) error {
	if err := r.queries.DeleteIndicatorResponseCacheByIndicator(ctx, "partnership_intensity"); err != nil {
		return fmt.Errorf("delete partnership intensity response cache: %w", err)
	}
	return nil
}

func (r *Repository) Process(
	ctx context.Context,
	threshold float64,
	minCount int,
) error {
	const op = "service.Service.processContractsForPairs"

	start := time.Now()
	if err := r.queries.ProcessPartnershipIntensityBasePairsByYear(ctx); err != nil {
		return fmt.Errorf("%s: insert base pair data by year: %w", op, err)
	}
	logger.Info(ctx, "Inserted base pair data by year",
		"op", op,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	stepStart := time.Now()
	if err := r.queries.UpdatePartnershipIntensitySupplierPercentageByYear(ctx); err != nil {
		return fmt.Errorf("%s: update supplier percentage: %w", op, err)
	}
	logger.Info(ctx, "Updated supplier percentages",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	stepStart = time.Now()
	if err := r.queries.UpdatePartnershipIntensityCustomerPercentageByYear(ctx); err != nil {
		return fmt.Errorf("%s: update customer percentage: %w", op, err)
	}
	logger.Info(ctx, "Updated customer percentages",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	stepStart = time.Now()
	err := r.queries.UpdatePartnershipIntensityHiddenByYear(
		ctx,
		db.UpdatePartnershipIntensityHiddenByYearParams{
			MinCount:  int32(minCount),
			Threshold: numeric(threshold),
		},
	)
	if err != nil {
		return fmt.Errorf("%s: update hidden flag by year: %w", op, err)
	}
	logger.Info(ctx, "Updated hidden flags by year",
		"op", op,
		"duration_ms", time.Since(stepStart).Milliseconds(),
	)

	logger.Info(ctx, "Processed customer supplier pairs by year",
		"op", op,
		"threshold", threshold,
		"min_count", minCount,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	logger.Info(ctx, "Completed customer supplier pairs processing",
		"op", op,
		"total_duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
