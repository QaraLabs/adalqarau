package collect_enstru_prices

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/adapter/goszakup"
	"github.com/DACA-Project/daca-api/internal/repository/enstru_price_data"
	"github.com/DACA-Project/daca-api/internal/repository/ref_enstru_registry"
	"github.com/DACA-Project/daca-api/internal/service/enstru_price_collector"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const defaultBatchSize = 100

func RunCollectEnstruPricesCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.DefaultCronTimeout)
	defer cancel()

	if !cfg.Cron.Jobs.CollectEnstruPrices.Enabled {
		logger.Error(ctx, "Cron job disabled: collecting ENSTRU prices")
		return
	}

	logger.Info(ctx, "Cron job started: syncing ENSTRU registry from contract_plans")

	// Initialize components
	enstruPriceRepo := enstru_price_data.NewRepository(pool)
	registryRepo := ref_enstru_registry.NewRepository(pool)
	client := goszakup.NewClient()
	svc := enstru_price_collector.NewService(enstruPriceRepo, client)

	// Get last processed plan ID from cron_info
	lastProcessedPlanID, err := enstruPriceRepo.GetLastProcessedPlanID(taskCtx)
	if err != nil {
		logger.Error(ctx, "Error getting last processed plan ID", logger.WithError(err))
		return
	}

	logger.Info(ctx, "Starting from plan ID", "last_processed_plan_id", lastProcessedPlanID)

	// Fetch batch of contract_plans
	plans, err := enstruPriceRepo.GetContractPlansBatch(taskCtx, lastProcessedPlanID, defaultBatchSize)
	if err != nil {
		logger.Error(ctx, "Error fetching contract plans batch", logger.WithError(err))
		return
	}

	if len(plans) == 0 {
		logger.Info(ctx, "No more contract plans to process")
		return
	}

	logger.Info(ctx, "Processing contract plans batch", "batch_size", len(plans))

	processedCount := 0
	newEnstruCount := 0
	maxPlanID := lastProcessedPlanID

	for _, plan := range plans {
		// Track the maximum plan ID seen
		if plan.ID > maxPlanID {
			maxPlanID = plan.ID
		}

		// Check if ENSTRU code already exists in registry
		exists, existsErr := registryRepo.Exists(taskCtx, plan.RefEnstruCode)
		if existsErr != nil {
			logger.Error(ctx, "Error checking ENSTRU existence",
				"enstru", plan.RefEnstruCode,
				logger.WithError(existsErr),
			)
			continue
		}

		if exists {
			logger.Debug(ctx, "ENSTRU already in registry, skipping",
				"enstru", plan.RefEnstruCode,
			)
			processedCount++
			continue
		}

		// Insert new ENSTRU code into registry
		_, insertErr := registryRepo.Insert(taskCtx, plan.RefEnstruCode)
		if insertErr != nil {
			logger.Error(ctx, "Error inserting ENSTRU into registry",
				"enstru", plan.RefEnstruCode,
				logger.WithError(insertErr),
			)
			// Continue with next plan even if insert fails (might be duplicate from another process)
			processedCount++
			continue
		}

		logger.Info(ctx, "Inserted new ENSTRU into registry",
			"enstru", plan.RefEnstruCode,
		)
		newEnstruCount++

		// Immediately trigger price collection for this new ENSTRU
		if collectErr := svc.CollectForSingleEnstru(taskCtx, plan.RefEnstruCode, plan.RefUnitsCode); collectErr != nil {
			logger.Error(ctx, "Error collecting prices for new ENSTRU",
				"enstru", plan.RefEnstruCode,
				"unit", plan.RefUnitsCode,
				logger.WithError(collectErr),
			)
			// Continue with next plan even if collection fails
		} else {
			logger.Info(ctx, "Successfully collected prices for new ENSTRU",
				"enstru", plan.RefEnstruCode,
				"unit", plan.RefUnitsCode,
			)
		}

		processedCount++
	}

	// Update last processed plan ID in cron_info
	if maxPlanID > lastProcessedPlanID {
		if updateErr := enstruPriceRepo.UpdateLastProcessedPlanID(taskCtx, maxPlanID); updateErr != nil {
			logger.Error(ctx, "Error updating last processed plan ID", logger.WithError(updateErr))
			return
		}
		logger.Info(ctx, "Updated last processed plan ID",
			"old_id", lastProcessedPlanID,
			"new_id", maxPlanID,
		)
	}

	logger.Info(ctx, "Cron job completed: syncing ENSTRU registry from contract_plans",
		"processed", processedCount,
		"new_enstru_codes", newEnstruCount,
	)
}
