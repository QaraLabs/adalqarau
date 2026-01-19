package contract

import (
	"context"
	"sync"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

// Worker ID constants.
const (
	workerIDMain = iota
	workerID1
	workerID2
	workerID3
	workerID4
	workerID5
)

// Worker boundary constants.
const (
	workerBoundary1 = 20_000_000
	workerBoundary2 = 16_000_000
	workerBoundary3 = 12_000_000
	workerBoundary4 = 4_000_000
)

// WorkerConfig defines a worker's configuration for parallel contract synchronization.
type WorkerConfig struct {
	ID         int
	EntityType string
	StopAtID   int64
}

// getDefaultWorkers returns the worker configuration for parallel sync.
// Worker 0 is the main worker that runs indefinitely.
// Workers 1-5 are range workers that stop when they reach their boundary.
func getDefaultWorkers() []WorkerConfig {
	return []WorkerConfig{
		{ID: workerIDMain, EntityType: "contract", StopAtID: 0},
		{ID: workerID1, EntityType: "contract_worker_1", StopAtID: workerBoundary1},
		{ID: workerID2, EntityType: "contract_worker_2", StopAtID: workerBoundary2},
		{ID: workerID3, EntityType: "contract_worker_3", StopAtID: workerBoundary3},
		{ID: workerID4, EntityType: "contract_worker_4", StopAtID: workerBoundary4},
		{ID: workerID5, EntityType: "contract_worker_5", StopAtID: 0},
	}
}

// FetchContractsParallel runs multiple workers to fetch contracts in parallel.
func (s *Service) FetchContractsParallel(ctx context.Context, cfg config.Config) error {
	workers := getDefaultWorkers()

	logger.Info(ctx, "Starting parallel contract sync",
		logger.WithInt("worker_count", len(workers)))

	var wg sync.WaitGroup

	for _, worker := range workers {
		wg.Add(1)
		go func(w WorkerConfig) {
			defer wg.Done()
			s.runWorker(ctx, cfg, w)
		}(worker)
	}

	wg.Wait()

	logger.Info(ctx, "Parallel contract sync completed")
	return nil
}

func (s *Service) runWorker(ctx context.Context, cfg config.Config, worker WorkerConfig) {
	after, err := s.repo.GetLastProcessedID(ctx, worker.EntityType)
	if err != nil {
		logger.Error(ctx, "Worker failed to get last processed ID",
			logger.WithInt("worker_id", worker.ID),
			logger.WithString("entity_type", worker.EntityType),
			logger.WithError(err))
		return
	}

	// Check if range worker is already completed (reached its boundary).
	if worker.StopAtID > 0 && after > 0 && after <= worker.StopAtID {
		logger.Info(ctx, "Worker already completed, skipping",
			logger.WithInt("worker_id", worker.ID),
			logger.WithInt64("last_processed", after),
			logger.WithInt64("stop_at", worker.StopAtID))
		return
	}

	logger.Info(ctx, "Worker started",
		logger.WithInt("worker_id", worker.ID),
		logger.WithString("entity_type", worker.EntityType),
		logger.WithInt64("current_position", after),
		logger.WithInt64("stop_at", worker.StopAtID))

	progress := s.initProgressTrackerForWorker(ctx, worker.ID)
	defer close(progress.done)

	for {
		select {
		case <-ctx.Done():
			logger.Info(ctx, "Worker canceled",
				logger.WithInt("worker_id", worker.ID),
				logger.WithInt("total_synced", progress.totalSynced))
			return
		default:
		}

		// Check if we've reached the boundary for range workers.
		if worker.StopAtID > 0 && after > 0 && after <= worker.StopAtID {
			logger.Info(ctx, "Worker completed (reached boundary)",
				logger.WithInt("worker_id", worker.ID),
				logger.WithInt64("stop_at", worker.StopAtID),
				logger.WithInt("total_synced", progress.totalSynced))
			return
		}

		contracts, shouldBreak, fetchErr := s.fetchBatch(ctx, cfg, after)
		if fetchErr != nil {
			logger.Error(ctx, "Worker fetch error",
				logger.WithInt("worker_id", worker.ID),
				logger.WithError(fetchErr))
			return
		}

		if shouldBreak {
			logger.Info(ctx, "Worker completed (no more contracts)",
				logger.WithInt("worker_id", worker.ID),
				logger.WithInt("total_synced", progress.totalSynced))
			return
		}

		if saveErr := s.SaveContracts(ctx, cfg, contracts); saveErr != nil {
			logger.Error(ctx, "Worker save error",
				logger.WithInt("worker_id", worker.ID),
				logger.WithError(saveErr))
			return
		}

		count := len(contracts)
		progress.totalSynced += count
		progress.batchSynced += count

		after = contracts[count-1].ID
		if updateErr := s.repo.UpdateLastProcessedID(ctx, worker.EntityType, after); updateErr != nil {
			logger.Error(ctx, "Worker failed to update progress",
				logger.WithInt("worker_id", worker.ID),
				logger.WithError(updateErr))
			return
		}
	}
}

func (s *Service) initProgressTrackerForWorker(ctx context.Context, workerID int) *progressTracker {
	progress := &progressTracker{
		done: make(chan struct{}),
	}

	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if progress.batchSynced > 0 {
					logger.Info(ctx, "Worker progress update",
						logger.WithInt("worker_id", workerID),
						logger.WithInt("synced_last_minute", progress.batchSynced),
						logger.WithInt("total_synced", progress.totalSynced))
					progress.batchSynced = 0
				}
			case <-progress.done:
				return
			}
		}
	}()

	return progress
}
