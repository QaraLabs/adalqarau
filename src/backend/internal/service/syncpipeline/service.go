package syncpipeline

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	syncrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	contractEntityType = "contract"
	syncBufferDays     = 3
	defaultLease       = 15 * time.Minute
)

type ContractRepository interface {
	GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error)
	UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error
}

type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

type SyncRepository interface {
	CreateRun(ctx context.Context, mode string, syncFrom time.Time, syncTo time.Time) (int64, error)
	EnqueueChunks(
		ctx context.Context,
		runID int64,
		syncFrom time.Time,
		syncTo time.Time,
		chunkDays int,
	) (int, error)
	ClaimChunks(
		ctx context.Context,
		workerID string,
		limit int,
		lease time.Duration,
	) ([]syncrepo.Chunk, error)
	CheckpointChunk(ctx context.Context, chunkID int64, cursorAfter int64, syncedCount int) error
	CompleteChunk(ctx context.Context, chunkID int64) error
	FailChunk(ctx context.Context, chunkID int64, runErr error) error
	CompleteReadyRuns(ctx context.Context) ([]syncrepo.Run, error)
	EnqueueTenderParticipants(ctx context.Context, trdBuyIDs []int64) error
	ClaimTenderJobs(
		ctx context.Context,
		workerID string,
		limit int,
		lease time.Duration,
	) ([]syncrepo.TenderJob, error)
	CompleteTenderJob(ctx context.Context, trdBuyID int64) error
	FailTenderJob(ctx context.Context, trdBuyID int64, runErr error) error
}

type Service struct {
	cfgRepo      ConfigRepository
	contractRepo ContractRepository
	syncRepo     SyncRepository
	contractSvc  *contractservice.Service
}

func NewService(
	cfgRepo ConfigRepository,
	contractRepo ContractRepository,
	syncRepo SyncRepository,
	contractSvc *contractservice.Service,
) *Service {
	return &Service{
		cfgRepo:      cfgRepo,
		contractRepo: contractRepo,
		syncRepo:     syncRepo,
		contractSvc:  contractSvc,
	}
}

func (s *Service) BusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error) {
	const op = "syncpipeline.Service.BusinessConfig"

	cfg, err := s.cfgRepo.GetBusinessConfig(ctx)
	if err != nil {
		return serviceconfig.DefaultBusinessConfig(), fmt.Errorf("%s: %w", op, err)
	}
	normalizeBusinessConfig(&cfg)
	return cfg, nil
}

func (s *Service) EnqueueIncremental(ctx context.Context) (int, error) {
	const op = "syncpipeline.Service.EnqueueIncremental"

	cfg, err := s.BusinessConfig(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	syncTo := time.Now().UTC()
	lastSync, err := s.contractRepo.GetLastSyncTime(ctx, contractEntityType)
	if err != nil {
		return 0, fmt.Errorf("%s: get last sync time: %w", op, err)
	}
	syncFrom := lastSync.UTC().AddDate(0, 0, -syncBufferDays)

	return s.enqueueRange(
		ctx,
		syncrepo.ModeIncremental,
		syncFrom,
		syncTo,
		cfg.ContractSyncChunkDays,
	)
}

func (s *Service) EnqueueRange(
	ctx context.Context,
	syncFrom time.Time,
	syncTo time.Time,
	chunkDays int,
) (int, error) {
	if chunkDays <= 0 {
		cfg, err := s.BusinessConfig(ctx)
		if err != nil {
			return 0, err
		}
		chunkDays = cfg.ContractSyncChunkDays
	}
	return s.enqueueRange(ctx, syncrepo.ModeBackfill, syncFrom, syncTo, chunkDays)
}

func (s *Service) ProcessContractChunksOnce(
	ctx context.Context,
	cfg config.Config,
	workerID string,
) (int, error) {
	const op = "syncpipeline.Service.ProcessContractChunksOnce"

	businessCfg, err := s.BusinessConfig(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	if !businessCfg.ContractSyncPipelineEnabled {
		return 0, nil
	}

	chunks, err := s.syncRepo.ClaimChunks(
		ctx,
		workerID,
		businessCfg.ContractSyncWorkerCount,
		defaultLease,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: claim chunks: %w", op, err)
	}

	processed := 0
	for _, chunk := range chunks {
		if err = s.processChunk(ctx, cfg, chunk); err != nil {
			logger.Error(ctx, "Contract sync chunk failed",
				slog.Int64("chunk_id", chunk.ID),
				logger.WithError(err))
			if failErr := s.syncRepo.FailChunk(ctx, chunk.ID, err); failErr != nil {
				return processed, fmt.Errorf("%s: fail chunk: %w", op, failErr)
			}
			continue
		}
		processed++
	}

	if err = s.advanceCompletedIncrementalRuns(ctx); err != nil {
		return processed, fmt.Errorf("%s: advance completed runs: %w", op, err)
	}

	return processed, nil
}

func (s *Service) ProcessTenderParticipantsOnce(
	ctx context.Context,
	cfg config.Config,
	workerID string,
) (int, error) {
	const op = "syncpipeline.Service.ProcessTenderParticipantsOnce"

	businessCfg, err := s.BusinessConfig(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	if !businessCfg.ContractSyncPipelineEnabled {
		return 0, nil
	}

	jobs, err := s.syncRepo.ClaimTenderJobs(
		ctx,
		workerID,
		businessCfg.ContractSyncTenderWorkerCount,
		defaultLease,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: claim tender jobs: %w", op, err)
	}

	processed := 0
	for _, job := range jobs {
		if err = s.contractSvc.FetchAndSaveTenderParticipantsByTrdBuyID(
			ctx,
			cfg,
			job.TrdBuyID,
		); err != nil {
			logger.Warn(ctx, "Tender participant sync job failed",
				slog.Int64("trd_buy_id", job.TrdBuyID),
				logger.WithError(err))
			if failErr := s.syncRepo.FailTenderJob(ctx, job.TrdBuyID, err); failErr != nil {
				return processed, fmt.Errorf("%s: fail tender job: %w", op, failErr)
			}
			continue
		}
		if err = s.syncRepo.CompleteTenderJob(ctx, job.TrdBuyID); err != nil {
			return processed, fmt.Errorf("%s: complete tender job: %w", op, err)
		}
		processed++
	}

	return processed, nil
}

func (s *Service) enqueueRange(
	ctx context.Context,
	mode string,
	syncFrom time.Time,
	syncTo time.Time,
	chunkDays int,
) (int, error) {
	const op = "syncpipeline.Service.enqueueRange"

	runID, err := s.syncRepo.CreateRun(ctx, mode, syncFrom.UTC(), syncTo.UTC())
	if err != nil {
		return 0, fmt.Errorf("%s: create run: %w", op, err)
	}

	chunks, err := s.syncRepo.EnqueueChunks(ctx, runID, syncFrom.UTC(), syncTo.UTC(), chunkDays)
	if err != nil {
		return 0, fmt.Errorf("%s: enqueue chunks: %w", op, err)
	}

	logger.Info(ctx, "Contract sync chunks enqueued",
		slog.Int64("run_id", runID),
		slog.String("mode", mode),
		slog.Int("chunks", chunks),
		slog.String("from", syncFrom.UTC().Format(time.RFC3339)),
		slog.String("to", syncTo.UTC().Format(time.RFC3339)))

	return chunks, nil
}

func (s *Service) processChunk(
	ctx context.Context,
	cfg config.Config,
	chunk syncrepo.Chunk,
) error {
	const op = "syncpipeline.Service.processChunk"

	cursorAfter := chunk.CursorAfter
	for {
		result, err := s.contractSvc.FetchAndSaveContractsPage(
			ctx,
			cfg,
			chunk.SyncFrom,
			chunk.SyncTo,
			cursorAfter,
		)
		if err != nil {
			return fmt.Errorf("%s: chunk %d: %w", op, chunk.ID, err)
		}
		if result.Done {
			if err = s.syncRepo.CompleteChunk(ctx, chunk.ID); err != nil {
				return fmt.Errorf("%s: complete chunk: %w", op, err)
			}
			return nil
		}

		if err = s.syncRepo.EnqueueTenderParticipants(ctx, result.TrdBuyIDs); err != nil {
			return fmt.Errorf("%s: enqueue tender participants: %w", op, err)
		}
		if err = s.syncRepo.CheckpointChunk(
			ctx,
			chunk.ID,
			result.NextCursor,
			result.Synced,
		); err != nil {
			return fmt.Errorf("%s: checkpoint chunk: %w", op, err)
		}

		cursorAfter = result.NextCursor
	}
}

func (s *Service) advanceCompletedIncrementalRuns(ctx context.Context) error {
	const op = "syncpipeline.Service.advanceCompletedIncrementalRuns"

	runs, err := s.syncRepo.CompleteReadyRuns(ctx)
	if err != nil {
		return fmt.Errorf("%s: complete ready runs: %w", op, err)
	}

	for _, run := range runs {
		if run.Mode != syncrepo.ModeIncremental {
			continue
		}
		if err = s.contractRepo.UpdateLastSyncTime(
			ctx,
			contractEntityType,
			run.SyncTo,
		); err != nil {
			return fmt.Errorf("%s: update last sync time for run %d: %w", op, run.ID, err)
		}
	}

	return nil
}

func normalizeBusinessConfig(cfg *serviceconfig.BusinessConfig) {
	if cfg.ContractSyncChunkDays <= 0 {
		cfg.ContractSyncChunkDays = serviceconfig.DefaultContractSyncChunkDays
	}
	if cfg.ContractSyncWorkerCount <= 0 {
		cfg.ContractSyncWorkerCount = serviceconfig.DefaultContractSyncWorkerCount
	}
	if cfg.ContractSyncTenderWorkerCount <= 0 {
		cfg.ContractSyncTenderWorkerCount = serviceconfig.DefaultContractSyncTenderWorkerCount
	}
}
