package superdumping

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (r *Repository) DeleteResponseCache(ctx context.Context) error {
	if err := r.queries.DeleteIndicatorResponseCacheByIndicator(ctx, "super_dumping"); err != nil {
		return fmt.Errorf("delete super dumping response cache: %w", err)
	}
	return nil
}
func (r *Repository) AvailableYears(ctx context.Context) ([]int32, error) {
	years, err := r.queries.GetAvailableYearsSuperDumping(ctx)
	if err != nil {
		return nil, fmt.Errorf("list super dumping years: %w", err)
	}
	return years, nil
}
func (r *Repository) AvailableTradeMethods(ctx context.Context) ([]string, error) {
	methods, err := r.queries.GetAvailableTradeMethodsSuperDumping(ctx)
	if err != nil {
		return nil, fmt.Errorf("list super dumping trade methods: %w", err)
	}
	return methods, nil
}

func (r *Repository) Process(
	ctx context.Context,
	percentageThreshold float64,
	sumThreshold float64,
) error {
	const op = "super_dumping.Service.processDumpingContracts"

	start := time.Now()

	result, err := r.queries.ProcessDumpingContracts(ctx, db.ProcessDumpingContractsParams{
		PercentageThreshold: numeric(percentageThreshold),
		SumThreshold:        sumThreshold,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Processed dumping contracts",
		"op", op,
		"hidden", result.HiddenCount,
		"upserted", result.UpsertedCount,
		"percentage_threshold", percentageThreshold,
		"sum_threshold", sumThreshold,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}
