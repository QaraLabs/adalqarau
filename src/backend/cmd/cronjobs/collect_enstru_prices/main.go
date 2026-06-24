//nolint:stylecheck
package collect_enstru_prices

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	enstru_price_collector "github.com/QaraLabs/adalqarau/src/backend/internal/service/enstru_price_collector"
	enstru_price_data "github.com/QaraLabs/adalqarau/src/backend/internal/service/enstru_price_data"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultBatchSize = 20
	minRemainingTime = 2 * time.Minute
)

type syncProcessor struct {
	ctx             context.Context
	queries         *db.Queries
	enstruPriceRepo *enstru_price_data.Service
	svc             *enstru_price_collector.Service
}

func RunCollectEnstruPricesCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "collect_enstru_prices.RunCollectEnstruPricesCron"

	if !cfg.Cron.Jobs.CollectEnstruPrices.Enabled {
		return fmt.Errorf("%s: cron job disabled: collecting ENSTRU prices", op)
	}

	logger.Info(ctx, "Cron job started: syncing ENSTRU registry from contract_plans", "op", op)

	// Initialize components
	queries := db.New(pool)
	enstruPriceRepo := enstru_price_data.NewService(pool)
	client := enstru_price_collector.PriceReportClient(goszakup.NewClient())
	svc := enstru_price_collector.NewService(enstruPriceRepo, client)

	// Process batch
	proc := &syncProcessor{
		ctx:             ctx,
		queries:         queries,
		enstruPriceRepo: enstruPriceRepo,
		svc:             svc,
	}

	totalProcessed := 0
	totalNewEnstru := 0
	for {
		if !hasEnoughTime(ctx) {
			logger.Info(ctx, "Stopping ENSTRU collection before job timeout",
				"op", op,
				"processed", totalProcessed,
				"new_enstru_codes", totalNewEnstru)
			return nil
		}

		processedCount, newEnstruCount, done, err := proc.processNextBatch(ctx, enstruPriceRepo)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		if done {
			logger.Info(ctx, "No more contract plans to process", "op", op)
			break
		}

		totalProcessed += processedCount
		totalNewEnstru += newEnstruCount
	}

	logger.Info(ctx, "Cron job completed: syncing ENSTRU registry from contract_plans",
		"op", op,
		"processed", totalProcessed,
		"new_enstru_codes", totalNewEnstru,
	)

	return nil
}

func (p *syncProcessor) processNextBatch(
	ctx context.Context,
	repo *enstru_price_data.Service,
) (int, int, bool, error) {
	const op = "collect_enstru_prices.processNextBatch"

	lastProcessedPlanID, err := repo.GetLastProcessedPlanID(ctx)
	if err != nil {
		return 0, 0, false, fmt.Errorf("%s: get last processed plan ID: %w", op, err)
	}

	logger.Info(
		ctx,
		"Starting ENSTRU batch",
		"op",
		op,
		"last_processed_plan_id",
		lastProcessedPlanID,
	)

	plans, err := repo.GetContractPlansBatch(
		ctx,
		lastProcessedPlanID,
		defaultBatchSize,
	)
	if err != nil {
		return 0, 0, false, fmt.Errorf("%s: get contract plans batch: %w", op, err)
	}

	if len(plans) == 0 {
		return 0, 0, true, nil
	}

	logger.Info(ctx, "Processing contract plans batch", "op", op, "batch_size", len(plans))

	processedCount, newEnstruCount, maxPlanID := p.processBatch(ctx, plans, lastProcessedPlanID)
	if updateErr := updateSyncProgress(
		ctx,
		repo,
		maxPlanID,
		lastProcessedPlanID,
	); updateErr != nil {
		return 0, 0, false, fmt.Errorf("%s: update sync progress: %w", op, updateErr)
	}

	return processedCount, newEnstruCount, false, nil
}

func (p *syncProcessor) processBatch(
	ctx context.Context,
	plans []struct {
		ID            int64
		RefEnstruCode string
		RefUnitsCode  string
	},
	lastProcessedPlanID int64,
) (int, int, int64) {
	processedCount := 0
	newEnstruCount := 0
	maxPlanID := lastProcessedPlanID

	for _, plan := range plans {
		if plan.ID > maxPlanID {
			maxPlanID = plan.ID
		}

		isNew := p.processPlan(ctx, plan)
		if isNew {
			newEnstruCount++
		}
		processedCount++
	}

	return processedCount, newEnstruCount, maxPlanID
}

func (p *syncProcessor) processPlan(ctx context.Context, plan struct {
	ID            int64
	RefEnstruCode string
	RefUnitsCode  string
},
) bool {
	// Check if ENSTRU code already exists in registry
	exists, err := p.queries.RefEnstruRegistryExists(p.ctx, plan.RefEnstruCode)
	if err != nil {
		logger.Error(ctx, "Error checking ENSTRU existence",
			"enstru", plan.RefEnstruCode,
			logger.WithError(err),
		)
		return false
	}

	if exists {
		logger.Debug(ctx, "ENSTRU already in registry, skipping", "enstru", plan.RefEnstruCode)
		return false
	}

	// Insert new ENSTRU code into registry
	_, insertErr := p.queries.CreateRefEnstruRegistry(p.ctx, plan.RefEnstruCode)
	if insertErr != nil {
		logger.Error(ctx, "Error inserting ENSTRU into registry",
			"enstru", plan.RefEnstruCode,
			logger.WithError(insertErr),
		)
		return false
	}

	logger.Info(ctx, "Inserted new ENSTRU into registry", "enstru", plan.RefEnstruCode)

	// Collect prices for this new ENSTRU
	p.collectPricesForEnstru(ctx, plan.RefEnstruCode, plan.RefUnitsCode)

	return true
}

func (p *syncProcessor) collectPricesForEnstru(ctx context.Context, enstruCode, unitCode string) {
	if err := p.svc.CollectForSingleEnstru(p.ctx, enstruCode, unitCode); err != nil {
		logger.Error(ctx, "Error collecting prices for new ENSTRU",
			"enstru", enstruCode,
			"unit", unitCode,
			logger.WithError(err),
		)
		return
	}

	logger.Info(ctx, "Successfully collected prices for new ENSTRU",
		"enstru", enstruCode,
		"unit", unitCode,
	)
}

func updateSyncProgress(
	ctx context.Context,
	repo *enstru_price_data.Service,
	maxID, lastID int64,
) error {
	if maxID > lastID {
		if err := repo.UpdateLastProcessedPlanID(ctx, maxID); err != nil {
			return err
		}
		logger.Info(ctx, "Updated last processed plan ID", "old_id", lastID, "new_id", maxID)
	}

	return nil
}

func hasEnoughTime(ctx context.Context) bool {
	deadline, ok := ctx.Deadline()
	if !ok {
		return true
	}

	return time.Until(deadline) > minRemainingTime
}
