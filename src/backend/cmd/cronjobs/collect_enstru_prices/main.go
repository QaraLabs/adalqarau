package collect_enstru_prices

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	enstru_price_data "github.com/QaraLabs/adalqarau/src/backend/internal/repository/enstru_price_data"
	ref_enstru_registry "github.com/QaraLabs/adalqarau/src/backend/internal/repository/ref_enstru_registry"
	enstru_price_collector "github.com/QaraLabs/adalqarau/src/backend/internal/service/enstru_price_collector"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultBatchSize = 20

type syncProcessor struct {
	ctx             context.Context
	registryRepo    *ref_enstru_registry.Repository
	enstruPriceRepo *enstru_price_data.Repository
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
	enstruPriceRepo := enstru_price_data.NewRepository(pool)
	registryRepo := ref_enstru_registry.NewRepository(pool)
	client := enstru_price_collector.PriceReportClient(goszakup.NewClient())
	svc := enstru_price_collector.NewService(enstruPriceRepo, client)

	// Get last processed plan ID from cron_info
	lastProcessedPlanID, err := enstruPriceRepo.GetLastProcessedPlanID(ctx)
	if err != nil {
		return fmt.Errorf("%s: get last processed plan ID: %w", op, err)
	}

	logger.Info(
		ctx,
		"Starting from plan ID",
		"op",
		op,
		"last_processed_plan_id",
		lastProcessedPlanID,
	)

	// Fetch batch of contract_plans
	plans, err := enstruPriceRepo.GetContractPlansBatch(
		ctx,
		lastProcessedPlanID,
		defaultBatchSize,
	)
	if err != nil {
		return fmt.Errorf("%s: get contract plans batch: %w", op, err)
	}

	if len(plans) == 0 {
		logger.Info(ctx, "No more contract plans to process", "op", op)
		return nil
	}

	logger.Info(ctx, "Processing contract plans batch", "op", op, "batch_size", len(plans))

	// Process batch
	proc := &syncProcessor{
		ctx:             ctx,
		registryRepo:    registryRepo,
		enstruPriceRepo: enstruPriceRepo,
		svc:             svc,
	}

	processedCount, newEnstruCount, maxPlanID := proc.processBatch(ctx, plans, lastProcessedPlanID)

	// Update progress
	if updateErr := updateSyncProgress(
		ctx,
		enstruPriceRepo,
		maxPlanID,
		lastProcessedPlanID,
	); updateErr != nil {
		return fmt.Errorf("%s: update sync progress: %w", op, updateErr)
	}

	logger.Info(ctx, "Cron job completed: syncing ENSTRU registry from contract_plans",
		"op", op,
		"processed", processedCount,
		"new_enstru_codes", newEnstruCount,
	)

	return nil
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
	exists, err := p.registryRepo.Exists(p.ctx, plan.RefEnstruCode)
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
	_, insertErr := p.registryRepo.Insert(p.ctx, plan.RefEnstruCode)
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
	repo *enstru_price_data.Repository,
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
