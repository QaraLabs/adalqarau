package fill_enstru_price_gaps

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/adapter/goszakup"
	"github.com/DACA-Project/daca-api/internal/repository/enstru_price_data"
	"github.com/DACA-Project/daca-api/internal/repository/ref_enstru_registry"
	"github.com/DACA-Project/daca-api/internal/service/enstru_price_collector"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const (
	defaultBatchSize = 50
	minYear          = 2016
)

func RunFillEnstruPriceGapsCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.DefaultCronTimeout)
	defer cancel()

	if !cfg.Cron.Jobs.FillEnstruPriceGaps.Enabled {
		logger.Error(ctx, "Cron job disabled: filling ENSTRU price gaps")
		return
	}

	logger.Info(ctx, "Cron job started: filling ENSTRU price gaps")

	// Initialize components
	enstruPriceRepo := enstru_price_data.NewRepository(pool)
	registryRepo := ref_enstru_registry.NewRepository(pool)
	client := goszakup.NewClient()
	svc := enstru_price_collector.NewService(enstruPriceRepo, client)

	// Get last processed registry ID from cron_info
	lastProcessedRegistryID, err := enstruPriceRepo.GetLastProcessedRegistryID(taskCtx)
	if err != nil {
		logger.Error(ctx, "Error getting last processed registry ID", logger.WithError(err))
		return
	}

	logger.Info(ctx, "Starting from registry ID", "last_processed_registry_id", lastProcessedRegistryID)

	// Fetch batch of ENSTRU codes from registry
	registryEntries, err := registryRepo.GetBatch(taskCtx, lastProcessedRegistryID, defaultBatchSize)
	if err != nil {
		logger.Error(ctx, "Error fetching registry batch", logger.WithError(err))
		return
	}

	if len(registryEntries) == 0 {
		logger.Info(ctx, "No more registry entries to process, resetting to start")
		// Reset to 0 to start over in the next run
		if resetErr := enstruPriceRepo.UpdateLastProcessedRegistryID(taskCtx, 0); resetErr != nil {
			logger.Error(ctx, "Error resetting last processed registry ID", logger.WithError(resetErr))
		}
		return
	}

	logger.Info(ctx, "Processing registry batch", "batch_size", len(registryEntries))

	currentYear := time.Now().Year()
	processedCount := 0
	gapsFilledCount := 0
	maxRegistryID := lastProcessedRegistryID

	for _, entry := range registryEntries {
		// Track the maximum registry ID seen
		if entry.ID > maxRegistryID {
			maxRegistryID = entry.ID
		}

		// Get distinct unit codes for this ENSTRU from contract_plans
		units, unitsErr := enstruPriceRepo.GetDistinctUnitsForEnstru(taskCtx, entry.RefEnstruCode)
		if unitsErr != nil {
			logger.Error(ctx, "Error getting distinct units for ENSTRU",
				"enstru", entry.RefEnstruCode,
				logger.WithError(unitsErr),
			)
			processedCount++
			continue
		}

		if len(units) == 0 {
			logger.Debug(ctx, "No units found for ENSTRU, skipping",
				"enstru", entry.RefEnstruCode,
			)
			processedCount++
			continue
		}

		// For each unit, check for missing years
		for _, unit := range units {
			hasAnyGaps := false
			for year := minYear; year <= currentYear; year++ {
				// Check if data exists for this combination
				hasData, hasErr := enstruPriceRepo.HasPriceData(taskCtx, entry.RefEnstruCode, unit, year)
				if hasErr != nil {
					logger.Error(ctx, "Error checking price data existence",
						"enstru", entry.RefEnstruCode,
						"unit", unit,
						"year", year,
						logger.WithError(hasErr),
					)
					continue
				}

				if !hasData {
					hasAnyGaps = true
					break
				}
			}

			// If there are any gaps for this ENSTRU+unit combo, collect all missing years
			if hasAnyGaps {
				logger.Info(ctx, "Filling gaps for ENSTRU+unit combination",
					"enstru", entry.RefEnstruCode,
					"unit", unit,
				)

				// Use CollectForSingleEnstru which will fill all missing years
				if collectErr := svc.CollectForSingleEnstru(taskCtx, entry.RefEnstruCode, unit); collectErr != nil {
					logger.Error(ctx, "Error filling gaps",
						"enstru", entry.RefEnstruCode,
						"unit", unit,
						logger.WithError(collectErr),
					)
					continue
				}

				gapsFilledCount++
				logger.Info(ctx, "Successfully filled gaps",
					"enstru", entry.RefEnstruCode,
					"unit", unit,
				)
			}
		}

		processedCount++
	}

	// Update last processed registry ID in cron_info
	if maxRegistryID > lastProcessedRegistryID {
		if updateErr := enstruPriceRepo.UpdateLastProcessedRegistryID(taskCtx, maxRegistryID); updateErr != nil {
			logger.Error(ctx, "Error updating last processed registry ID", logger.WithError(updateErr))
			return
		}
		logger.Info(ctx, "Updated last processed registry ID",
			"old_id", lastProcessedRegistryID,
			"new_id", maxRegistryID,
		)
	}

	logger.Info(ctx, "Cron job completed: filling ENSTRU price gaps",
		"processed", processedCount,
		"gaps_filled", gapsFilledCount,
	)
}
