package fill_enstru_price_gaps

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/adapter/goszakup"
	"github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/model/ref_enstru_registry"
	"github.com/DACA-Project/daca-api/internal/repository/enstru_price_data"
	refEnstruRegistry "github.com/DACA-Project/daca-api/internal/repository/ref_enstru_registry"
	"github.com/DACA-Project/daca-api/internal/service/enstru_price_collector"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const (
	defaultBatchSize = 50
)

type processor struct {
	ctx             context.Context
	enstruPriceRepo *enstru_price_data.Repository
	svc             *enstru_price_collector.Service
	currentYear     int
}

func RunFillEnstruPriceGapsCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	if !cfg.Cron.Jobs.FillEnstruPriceGaps.Enabled {
		logger.Error(ctx, "Cron job disabled: filling ENSTRU price gaps")
		return
	}

	logger.Info(ctx, "Cron job started: filling ENSTRU price gaps")

	// Initialize components
	enstruPriceRepo := enstru_price_data.NewRepository(pool)
	registryRepo := refEnstruRegistry.NewRepository(pool)
	client := goszakup.NewClient()
	svc := enstru_price_collector.NewService(enstruPriceRepo, client)

	// Get last processed registry ID from cron_info
	lastProcessedRegistryID, err := enstruPriceRepo.GetLastProcessedRegistryID(taskCtx)
	if err != nil {
		logger.Error(ctx, "Error getting last processed registry ID", logger.WithError(err))
		return
	}

	logger.Info(
		ctx,
		"Starting from registry ID",
		"last_processed_registry_id",
		lastProcessedRegistryID,
	)

	// Fetch batch of ENSTRU codes from registry
	registryEntries, err := registryRepo.GetBatch(
		taskCtx,
		lastProcessedRegistryID,
		defaultBatchSize,
	)
	if err != nil {
		logger.Error(ctx, "Error fetching registry batch", logger.WithError(err))
		return
	}

	if len(registryEntries) == 0 {
		handleEmptyBatch(taskCtx, ctx, enstruPriceRepo)
		return
	}

	logger.Info(ctx, "Processing registry batch", "batch_size", len(registryEntries))

	// Process batch
	proc := &processor{
		ctx:             taskCtx,
		enstruPriceRepo: enstruPriceRepo,
		svc:             svc,
		currentYear:     time.Now().Year(),
	}

	processedCount, gapsFilledCount, maxRegistryID := proc.processBatch(
		ctx,
		registryEntries,
		lastProcessedRegistryID,
	)

	// Update progress
	updateProgress(taskCtx, ctx, enstruPriceRepo, maxRegistryID, lastProcessedRegistryID)

	logger.Info(ctx, "Cron job completed: filling ENSTRU price gaps",
		"processed", processedCount,
		"gaps_filled", gapsFilledCount,
	)
}

func handleEmptyBatch(taskCtx, ctx context.Context, repo *enstru_price_data.Repository) {
	logger.Info(ctx, "No more registry entries to process, resetting to start")
	if resetErr := repo.UpdateLastProcessedRegistryID(taskCtx, 0); resetErr != nil {
		logger.Error(ctx, "Error resetting last processed registry ID", logger.WithError(resetErr))
	}
}

func (p *processor) processBatch(
	ctx context.Context,
	entries []ref_enstru_registry.RefEnstruRegistry,
	lastProcessedRegistryID int64,
) (int, int, int64) {
	maxRegistryID := lastProcessedRegistryID
	processedCount := 0
	gapsFilledCount := 0

	for _, entry := range entries {
		if entry.ID > maxRegistryID {
			maxRegistryID = entry.ID
		}

		filled := p.processEntry(ctx, entry)
		gapsFilledCount += filled
		processedCount++
	}

	return processedCount, gapsFilledCount, maxRegistryID
}

func (p *processor) processEntry(
	ctx context.Context,
	entry ref_enstru_registry.RefEnstruRegistry,
) int {
	units, err := p.enstruPriceRepo.GetDistinctUnitsForEnstru(p.ctx, entry.RefEnstruCode)
	if err != nil {
		logger.Error(ctx, "Error getting distinct units for ENSTRU",
			"enstru", entry.RefEnstruCode,
			logger.WithError(err),
		)
		return 0
	}

	if len(units) == 0 {
		logger.Debug(ctx, "No units found for ENSTRU, skipping", "enstru", entry.RefEnstruCode)
		return 0
	}

	return p.processUnits(ctx, entry.RefEnstruCode, units)
}

func (p *processor) processUnits(ctx context.Context, enstruCode string, units []string) int {
	gapsFilledCount := 0

	for _, unit := range units {
		if p.hasGaps(ctx, enstruCode, unit) {
			if p.fillGaps(ctx, enstruCode, unit) {
				gapsFilledCount++
			}
		}
	}

	return gapsFilledCount
}

func (p *processor) hasGaps(ctx context.Context, enstruCode, unit string) bool {
	for year := contract.MinFinYear; year <= p.currentYear; year++ {
		hasData, err := p.enstruPriceRepo.HasPriceData(p.ctx, enstruCode, unit, year)
		if err != nil {
			logger.Error(ctx, "Error checking price data existence",
				"enstru", enstruCode,
				"unit", unit,
				"year", year,
				logger.WithError(err),
			)
			continue
		}

		if !hasData {
			return true
		}
	}

	return false
}

func (p *processor) fillGaps(ctx context.Context, enstruCode, unit string) bool {
	logger.Info(ctx, "Filling gaps for ENSTRU+unit combination",
		"enstru", enstruCode,
		"unit", unit,
	)

	if err := p.svc.CollectForSingleEnstru(p.ctx, enstruCode, unit); err != nil {
		logger.Error(ctx, "Error filling gaps",
			"enstru", enstruCode,
			"unit", unit,
			logger.WithError(err),
		)
		return false
	}

	logger.Info(ctx, "Successfully filled gaps", "enstru", enstruCode, "unit", unit)
	return true
}

func updateProgress(
	taskCtx, ctx context.Context,
	repo *enstru_price_data.Repository,
	maxID, lastID int64,
) {
	if maxID > lastID {
		if err := repo.UpdateLastProcessedRegistryID(taskCtx, maxID); err != nil {
			logger.Error(ctx, "Error updating last processed registry ID", logger.WithError(err))
			return
		}
		logger.Info(ctx, "Updated last processed registry ID", "old_id", lastID, "new_id", maxID)
	}
}
