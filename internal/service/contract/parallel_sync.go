package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const contractEntityType = "contract"

// FetchContractsParallel runs the main contract sync worker.
// Historical data collection is complete, so only the main forward-sync worker remains.
func (s *Service) FetchContractsParallel(ctx context.Context, cfg config.Config) error {
	logger.Info(ctx, "Starting contract sync")

	after, err := s.repo.GetLastProcessedID(ctx, contractEntityType)
	if err != nil {
		logger.Error(ctx, "Failed to get last processed ID", logger.WithError(err))
		return err
	}

	logger.Info(ctx, "Contract sync started",
		logger.WithInt64("current_position", after))

	progress := s.initProgressTracker(ctx)
	defer close(progress.done)

	for {
		select {
		case <-ctx.Done():
			logger.Info(ctx, "Contract sync canceled",
				logger.WithInt("total_synced", progress.totalSynced))
			return ctx.Err()
		default:
		}

		contracts, shouldBreak, fetchErr := s.fetchBatch(ctx, cfg, after)
		if fetchErr != nil {
			logger.Error(ctx, "Fetch error", logger.WithError(fetchErr))
			return fetchErr
		}

		if shouldBreak {
			logger.Info(ctx, "Contract sync completed (no more contracts)",
				logger.WithInt("total_synced", progress.totalSynced))
			return nil
		}

		if saveErr := s.SaveContracts(ctx, cfg, contracts); saveErr != nil {
			logger.Error(ctx, "Save error", logger.WithError(saveErr))
			return saveErr
		}

		count := len(contracts)
		progress.totalSynced += count
		progress.batchSynced += count

		after = contracts[count-1].ID
		if updateErr := s.repo.UpdateLastProcessedID(ctx, contractEntityType, after); updateErr != nil {
			logger.Error(ctx, "Failed to update progress", logger.WithError(updateErr))
			return updateErr
		}
	}
}
