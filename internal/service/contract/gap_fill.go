package contract

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/config"
	contractmodel "github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const (
	gapFillBatchSize      = 50   // Number of IDs to query from API at once
	gapFillProgressLogMin = 1000 // Log progress every N IDs processed
	gapFillAPIDelay       = 10 * time.Millisecond
)

type gapFillState struct {
	entityType      string
	currentID       int64
	endID           int64
	existingIDs     map[int64]struct{}
	totalMissing    int
	totalFound      int
	lastProgressLog int64
	progress        *progressTracker
}

// GapFillContracts scans the given ID range and fetches any missing contracts from the API.
// When finished, it removes its entry from cron_info.
func (s *Service) GapFillContracts(
	ctx context.Context,
	cfg config.Config,
	entityType string,
	startID, endID int64,
) error {
	logger.Info(ctx, "Starting gap fill worker",
		logger.WithString("entity_type", entityType),
		logger.WithInt64("start_id", startID),
		logger.WithInt64("end_id", endID))

	state, err := s.initGapFillState(ctx, entityType, startID, endID)
	if err != nil {
		return err
	}
	defer close(state.progress.done)

	if err = s.processGapFillBatches(ctx, cfg, state); err != nil {
		return err
	}

	return s.finalizeGapFill(ctx, entityType, startID, endID, state)
}

func (s *Service) initGapFillState(
	ctx context.Context,
	entityType string,
	startID, endID int64,
) (*gapFillState, error) {
	lastProcessedID, err := s.repo.GetLastProcessedID(ctx, entityType)
	if err != nil {
		logger.Error(ctx, "Failed to get last processed ID", logger.WithError(err))
		return nil, err
	}

	currentID := startID
	if lastProcessedID > startID && lastProcessedID < endID {
		currentID = lastProcessedID
		logger.Info(ctx, "Resuming from last processed ID",
			logger.WithInt64("resume_from", currentID))
	}

	existingIDs, err := s.repo.GetExistingContractIDsInRange(ctx, currentID, endID)
	if err != nil {
		logger.Error(ctx, "Failed to get existing contract IDs", logger.WithError(err))
		return nil, err
	}
	logger.Info(ctx, "Found existing contracts in range",
		logger.WithInt("count", len(existingIDs)))

	return &gapFillState{
		entityType:      entityType,
		currentID:       currentID,
		endID:           endID,
		existingIDs:     existingIDs,
		totalMissing:    0,
		totalFound:      0,
		lastProgressLog: currentID,
		progress:        s.initProgressTracker(ctx),
	}, nil
}

func (s *Service) processGapFillBatches(
	ctx context.Context,
	cfg config.Config,
	state *gapFillState,
) error {
	for state.currentID < state.endID {
		select {
		case <-ctx.Done():
			logger.Info(ctx, "Gap fill worker canceled",
				logger.WithString("entity_type", state.entityType),
				logger.WithInt("total_found", state.totalFound))
			return ctx.Err()
		default:
		}

		missingIDs := s.collectMissingIDs(state)
		s.logProgressIfNeeded(ctx, state)

		if len(missingIDs) == 0 {
			continue
		}

		state.totalMissing += len(missingIDs)

		if err := s.processMissingBatch(ctx, cfg, state, missingIDs); err != nil {
			return err
		}

		time.Sleep(gapFillAPIDelay)
	}
	return nil
}

func (s *Service) collectMissingIDs(state *gapFillState) []int64 {
	missingIDs := make([]int64, 0, gapFillBatchSize)
	for state.currentID < state.endID && len(missingIDs) < gapFillBatchSize {
		if _, exists := state.existingIDs[state.currentID]; !exists {
			missingIDs = append(missingIDs, state.currentID)
		}
		state.currentID++
	}
	return missingIDs
}

func (s *Service) logProgressIfNeeded(ctx context.Context, state *gapFillState) {
	if state.currentID-state.lastProgressLog >= gapFillProgressLogMin {
		logger.Info(ctx, "Gap fill progress",
			logger.WithString("entity_type", state.entityType),
			logger.WithInt64("current_id", state.currentID),
			logger.WithInt64("end_id", state.endID),
			logger.WithInt("total_found", state.totalFound),
			logger.WithInt("total_missing_checked", state.totalMissing))
		state.lastProgressLog = state.currentID
	}
}

func (s *Service) processMissingBatch(
	ctx context.Context,
	cfg config.Config,
	state *gapFillState,
	missingIDs []int64,
) error {
	contracts, queryErr := s.queryContracts(ctx, cfg, Filter{IDs: missingIDs})
	if queryErr != nil {
		logger.Warn(ctx, "Failed to query contracts batch, continuing",
			logger.WithError(queryErr),
			logger.WithInt64("batch_start", missingIDs[0]))
		return s.updateGapFillProgress(ctx, state)
	}

	if len(contracts) > 0 {
		s.updateFoundContracts(ctx, cfg, state, contracts)
	}

	return s.updateGapFillProgress(ctx, state)
}

func (s *Service) updateFoundContracts(
	ctx context.Context,
	cfg config.Config,
	state *gapFillState,
	contracts []contractmodel.Contract,
) {
	state.totalFound += len(contracts)
	state.progress.totalSynced += len(contracts)
	state.progress.batchSynced += len(contracts)

	if err := s.SaveContracts(ctx, cfg, contracts); err != nil {
		logger.Error(ctx, "Failed to save contracts", logger.WithError(err))
	}
}

func (s *Service) updateGapFillProgress(ctx context.Context, state *gapFillState) error {
	if err := s.repo.UpdateLastProcessedID(ctx, state.entityType, state.currentID); err != nil {
		logger.Error(ctx, "Failed to update progress", logger.WithError(err))
		return err
	}
	return nil
}

func (s *Service) finalizeGapFill(
	ctx context.Context,
	entityType string,
	startID, endID int64,
	state *gapFillState,
) error {
	logger.Info(ctx, "Gap fill worker completed",
		logger.WithString("entity_type", entityType),
		logger.WithInt64("start_id", startID),
		logger.WithInt64("end_id", endID),
		logger.WithInt("total_found", state.totalFound),
		logger.WithInt("total_missing_checked", state.totalMissing))

	if err := s.repo.DeleteCronInfo(ctx, entityType); err != nil {
		logger.Error(ctx, "Failed to delete cron_info entry",
			logger.WithString("entity_type", entityType),
			logger.WithError(err))
		return fmt.Errorf("failed to delete cron_info: %w", err)
	}

	logger.Info(ctx, "Gap fill worker removed from cron_info",
		logger.WithString("entity_type", entityType))

	return nil
}
