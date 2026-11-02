package syncpipeline

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	syncmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/syncpipeline"
)

const (
	contractEntityType      = "contract"
	archivalSyncStartYear   = 2016
	syncBufferDays          = 3
	maxArchivalPagesPerCall = 3
	modeIncremental         = "incremental"
	modeBackfill            = "backfill"
)

type ContractRepository interface {
	GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error)
}

type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

// ContractIngestion is the pipeline-owned boundary to procurement ingestion.
// Bootstrap composes its implementation; the pipeline does not depend on a
// sibling service package or concrete implementation.
type ContractIngestion interface {
	FetchAndSaveContractsPage(context.Context, time.Time, time.Time, int64) (syncmodel.SyncPageResult, error)
	FetchAndSaveArchivalContractsPage(context.Context, int, int64) (syncmodel.SyncPageResult, error)
	FetchAndSaveTenderParticipantsByTrdBuyID(context.Context, int64) error
}

type chunk = syncmodel.Chunk
type archivalTask = syncmodel.ArchivalTask
type tenderJob = syncmodel.TenderJob

type Repository interface {
	EnqueueRange(context.Context, syncmodel.RunMode, time.Time, time.Time, int) (int64, int, error)
	EnsureArchivalTasks(context.Context, int, int) error
	ClaimArchivalTasks(context.Context, string, int) ([]syncmodel.ArchivalTask, error)
	CheckpointArchivalTask(context.Context, syncmodel.ArchivalTask, int64, int) error
	ReleaseArchivalTask(context.Context, syncmodel.ArchivalTask) error
	CompleteArchivalTask(context.Context, syncmodel.ArchivalTask) error
	FailArchivalTask(context.Context, syncmodel.ArchivalTask, error) error
	ClaimChunks(context.Context, string, int) ([]syncmodel.Chunk, error)
	CheckpointChunk(context.Context, syncmodel.Chunk, int64, int) error
	CompleteChunk(context.Context, syncmodel.Chunk) error
	ReleaseChunk(context.Context, syncmodel.Chunk) error
	FailChunk(context.Context, syncmodel.Chunk, error) error
	CompleteReadyRuns(context.Context) error
	EnqueueTenderParticipants(context.Context, []syncmodel.TenderObservation) error
	ClaimTenderJobs(context.Context, string, int) ([]syncmodel.TenderJob, error)
	CompleteTenderJob(context.Context, syncmodel.TenderJob) error
	FailTenderJob(context.Context, syncmodel.TenderJob, error) error
}

type Service struct {
	logger       *slog.Logger
	cfgRepo      ConfigRepository
	contractRepo ContractRepository
	repository   Repository
	ingestion    ContractIngestion
}

func NewService(
	logger *slog.Logger,
	cfgRepo ConfigRepository,
	contractRepo ContractRepository,
	repository Repository,
	ingestion ContractIngestion,
) *Service {
	return &Service{
		logger:       logging.Required(logger),
		cfgRepo:      cfgRepo,
		contractRepo: contractRepo,
		repository:   repository,
		ingestion:    ingestion,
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
	if !cfg.ContractSyncPipelineEnabled {
		return 0, nil
	}

	syncTo := time.Now().UTC()
	lastSync, err := s.contractRepo.GetLastSyncTime(ctx, contractEntityType)
	if err != nil {
		return 0, fmt.Errorf("%s: get last sync time: %w", op, err)
	}
	syncFrom := lastSync.UTC().AddDate(0, 0, -syncBufferDays)

	return s.enqueueRange(
		ctx,
		modeIncremental,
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
	return s.enqueueRange(ctx, modeBackfill, syncFrom, syncTo, chunkDays)
}

func (s *Service) ProcessContractChunksOnce(
	ctx context.Context,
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

	chunks, err := s.claimChunks(ctx, workerID, businessCfg.ContractSyncWorkerCount)
	if err != nil {
		return 0, fmt.Errorf("%s: claim chunks: %w", op, err)
	}

	processed, err := s.processClaimedChunks(ctx, chunks)
	if err != nil {
		return processed, fmt.Errorf("%s: %w", op, err)
	}

	if err = s.advanceCompletedIncrementalRuns(ctx); err != nil {
		return processed, fmt.Errorf("%s: advance completed runs: %w", op, err)
	}

	return processed, nil
}

func (s *Service) ProcessArchivalContractSyncTasksOnce(
	ctx context.Context,
	workerID string,
) (int, error) {
	const op = "syncpipeline.Service.ProcessArchivalContractSyncTasksOnce"

	businessCfg, err := s.BusinessConfig(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	if !businessCfg.ContractSyncPipelineEnabled {
		return 0, nil
	}

	currentYear := time.Now().UTC().Year()
	if err = s.ensureArchivalContractSyncTasks(
		ctx,
		archivalSyncStartYear,
		currentYear,
	); err != nil {
		return 0, fmt.Errorf("%s: ensure tasks: %w", op, err)
	}

	limit := businessCfg.ContractSyncWorkerCount
	if limit <= 0 {
		limit = 1
	}

	tasks, err := s.claimArchivalContractSyncTasks(ctx, workerID, limit)
	if err != nil {
		return 0, fmt.Errorf("%s: claim tasks: %w", op, err)
	}
	if len(tasks) == 0 {
		return 0, nil
	}

	return s.processClaimedArchivalTasks(ctx, tasks)
}

func (s *Service) ProcessTenderParticipantsOnce(
	ctx context.Context,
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

	jobs, err := s.claimTenderJobs(ctx, workerID, businessCfg.ContractSyncTenderWorkerCount)
	if err != nil {
		return 0, fmt.Errorf("%s: claim tender jobs: %w", op, err)
	}

	processed := 0
	if len(jobs) == 0 {
		return processed, nil
	}

	var (
		group errgroup.Group
		mu    sync.Mutex
	)
	for _, job := range jobs {
		group.Go(func() error {
			completed, processErr := s.processTenderJob(ctx, job)
			if processErr != nil {
				return processErr
			}
			if !completed {
				return nil
			}

			mu.Lock()
			processed++
			mu.Unlock()
			return nil
		})
	}

	if groupErr := group.Wait(); groupErr != nil {
		return processed, fmt.Errorf("%s: %w", op, groupErr)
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

	runID, chunks, err := s.repository.EnqueueRange(ctx, syncmodel.RunMode(mode), syncFrom.UTC(), syncTo.UTC(), chunkDays)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	s.logger.InfoContext(ctx, "Contract sync chunks enqueued",
		slog.Int64("run_id", runID),
		slog.String("mode", mode),
		slog.Int("chunks", chunks),
		slog.String("from", syncFrom.UTC().Format(time.RFC3339)),
		slog.String("to", syncTo.UTC().Format(time.RFC3339)))

	return chunks, nil
}

func (s *Service) processChunk(
	ctx context.Context,
	chunk chunk,
) error {
	const op = "syncpipeline.Service.processChunk"

	cursorAfter := chunk.CursorAfter
	for {
		cfg, err := s.BusinessConfig(ctx)
		if err != nil {
			return fmt.Errorf("%s: check pause status: %w", op, err)
		}
		if !cfg.ContractSyncPipelineEnabled {
			return s.repository.ReleaseChunk(ctx, chunk)
		}
		result, err := s.ingestion.FetchAndSaveContractsPage(
			ctx,
			chunk.SyncFrom,
			chunk.SyncTo,
			cursorAfter,
		)
		if err != nil {
			return fmt.Errorf("%s: chunk %d: %w", op, chunk.ID, err)
		}
		if result.Done {
			if err = s.completeChunk(ctx, chunk.ID, chunk.LeaseOwner); err != nil {
				return fmt.Errorf("%s: complete chunk: %w", op, err)
			}
			return nil
		}

		if err = s.enqueueTenderParticipants(ctx, tenderObservations(result)); err != nil {
			return fmt.Errorf("%s: enqueue tender participants: %w", op, err)
		}
		if err = s.checkpointChunk(
			ctx,
			chunk.ID,
			chunk.LeaseOwner,
			result.NextCursor,
			result.Synced,
		); err != nil {
			return fmt.Errorf("%s: checkpoint chunk: %w", op, err)
		}

		cursorAfter = result.NextCursor
	}
}

func (s *Service) processClaimedChunks(
	ctx context.Context,
	chunks []chunk,
) (int, error) {
	if len(chunks) == 0 {
		return 0, nil
	}

	var (
		group     errgroup.Group
		mu        sync.Mutex
		processed int
	)
	for _, claimedChunk := range chunks {
		group.Go(func() error {
			if err := s.processChunk(ctx, claimedChunk); err != nil {
				s.logger.ErrorContext(ctx, "Contract sync chunk failed",
					slog.Int64("chunk_id", claimedChunk.ID),
					logging.WithError(err))
				if failErr := s.failChunk(ctx, claimedChunk.ID, claimedChunk.LeaseOwner, err); failErr != nil {
					return fmt.Errorf("fail chunk %d: %w", claimedChunk.ID, failErr)
				}
				return nil
			}

			mu.Lock()
			processed++
			mu.Unlock()
			return nil
		})
	}
	err := group.Wait()

	return processed, err
}

func (s *Service) processArchivalContractTask(
	ctx context.Context,
	task archivalTask,
	maxPages int,
) (int, error) {
	var errPaused = errors.New("sync pipeline paused")
	pageProcessor := func(
		ctx context.Context,
		finYear int,
		cursorAfter int64,
	) (syncmodel.SyncPageResult, error) {
		cfg, err := s.BusinessConfig(ctx)
		if err != nil {
			return syncmodel.SyncPageResult{}, err
		}
		if !cfg.ContractSyncPipelineEnabled {
			if err = s.releaseArchivalContractSyncTask(ctx, task.ID, task.LeaseOwner); err != nil {
				return syncmodel.SyncPageResult{}, err
			}
			return syncmodel.SyncPageResult{}, errPaused
		}
		return s.ingestion.FetchAndSaveArchivalContractsPage(ctx, finYear, cursorAfter)
	}

	processedPages, err := processArchivalContractTaskPages(
		ctx,
		task,
		maxPages,
		pageProcessor,
		s.enqueueTenderParticipants,
		func(ctx context.Context, taskID int64, cursorAfter int64, contractsSynced int) error {
			return s.checkpointArchivalContractSyncTask(
				ctx,
				taskID,
				task.LeaseOwner,
				cursorAfter,
				contractsSynced,
			)
		},
		func(ctx context.Context, taskID int64) error {
			return s.releaseArchivalContractSyncTask(ctx, taskID, task.LeaseOwner)
		},
		func(ctx context.Context, taskID int64) error {
			return s.completeArchivalContractSyncTask(ctx, taskID, task.LeaseOwner)
		},
	)
	if errors.Is(err, errPaused) {
		return processedPages, nil
	}
	if err != nil {
		return 0, err
	}

	if processedPages > 0 {
		s.logger.InfoContext(ctx, "Archival contract sync task pages processed",
			slog.Int("task_id", int(task.ID)),
			slog.Int("pages", processedPages),
		)
	}

	return processedPages, nil
}

func (s *Service) processClaimedArchivalTasks(
	ctx context.Context,
	tasks []archivalTask,
) (int, error) {
	if len(tasks) == 0 {
		return 0, nil
	}

	var (
		group     errgroup.Group
		mu        sync.Mutex
		processed int
	)
	for _, task := range tasks {
		group.Go(func() error {
			processedPages, err := s.processArchivalContractTask(
				ctx,
				task,
				maxArchivalPagesPerCall,
			)
			if err != nil {
				s.logger.ErrorContext(ctx, "Archival contract sync task failed",
					slog.Int64("task_id", task.ID),
					slog.Int64("fin_year", int64(task.FinYear)),
					logging.WithError(err))
				if failErr := s.failArchivalContractSyncTask(
					ctx,
					task.ID,
					task.LeaseOwner,
					err,
				); failErr != nil {
					return fmt.Errorf("fail task %d: %w", task.ID, failErr)
				}
				return nil
			}

			mu.Lock()
			processed += processedPages
			mu.Unlock()
			return nil
		})
	}
	err := group.Wait()

	return processed, err
}

func (s *Service) processTenderJob(
	ctx context.Context,
	job tenderJob,
) (bool, error) {
	const op = "syncpipeline.Service.processTenderJob"

	if err := s.ingestion.FetchAndSaveTenderParticipantsByTrdBuyID(
		ctx,
		job.TrdBuyID,
	); err != nil {
		s.logger.WarnContext(ctx, "Tender participant sync job failed",
			slog.Int64("trd_buy_id", job.TrdBuyID),
			logging.WithError(err))
		if failErr := s.failTenderJob(ctx, job.TrdBuyID, job.LeaseOwner, err); failErr != nil {
			return false, fmt.Errorf("%s: fail tender job: %w", op, failErr)
		}
		return false, nil
	}
	if err := s.completeTenderJob(ctx, job.TrdBuyID, job.LeaseOwner); err != nil {
		return false, fmt.Errorf("%s: complete tender job: %w", op, err)
	}
	return true, nil
}

func processArchivalContractTaskPages(
	ctx context.Context,
	task archivalTask,
	maxPages int,
	fetchPageFn func(context.Context, int, int64) (syncmodel.SyncPageResult, error),
	enqueueTenderParticipantsFn func(context.Context, []syncmodel.TenderObservation) error,
	checkpointFn func(context.Context, int64, int64, int) error,
	releaseFn func(context.Context, int64) error,
	completeFn func(context.Context, int64) error,
) (int, error) {
	if maxPages <= 0 {
		maxPages = 1
	}

	cursorAfter := task.CursorAfter
	processedPages := 0

	for processedPages < maxPages {
		result, err := fetchPageFn(ctx, int(task.FinYear), cursorAfter)
		if err != nil {
			return processedPages, err
		}

		processedPages++
		if result.Done {
			if err = completeFn(ctx, task.ID); err != nil {
				return processedPages, fmt.Errorf("complete task %d: %w", task.ID, err)
			}
			return processedPages, nil
		}

		if err = enqueueTenderParticipantsFn(ctx, tenderObservations(result)); err != nil {
			return processedPages, fmt.Errorf("enqueue tender participants: %w", err)
		}
		if err = checkpointFn(ctx, task.ID, result.NextCursor, result.Synced); err != nil {
			return processedPages, fmt.Errorf("checkpoint task %d: %w", task.ID, err)
		}

		cursorAfter = result.NextCursor
	}

	if err := releaseFn(ctx, task.ID); err != nil {
		return processedPages, fmt.Errorf("release task %d: %w", task.ID, err)
	}
	return processedPages, nil
}

func (s *Service) ensureArchivalContractSyncTasks(ctx context.Context, startYear, endYear int) error {
	return s.repository.EnsureArchivalTasks(ctx, startYear, endYear)
}

func (s *Service) claimArchivalContractSyncTasks(ctx context.Context, workerID string, limit int) ([]archivalTask, error) {
	return s.repository.ClaimArchivalTasks(ctx, workerID, limit)
}

func (s *Service) checkpointArchivalContractSyncTask(ctx context.Context, taskID int64, leaseOwner string, cursorAfter int64, synced int) error {
	return s.repository.CheckpointArchivalTask(ctx, archivalTask{ID: taskID, LeaseOwner: leaseOwner}, cursorAfter, synced)
}

func (s *Service) releaseArchivalContractSyncTask(ctx context.Context, taskID int64, leaseOwner string) error {
	return s.repository.ReleaseArchivalTask(ctx, archivalTask{ID: taskID, LeaseOwner: leaseOwner})
}

func (s *Service) completeArchivalContractSyncTask(ctx context.Context, taskID int64, leaseOwner string) error {
	return s.repository.CompleteArchivalTask(ctx, archivalTask{ID: taskID, LeaseOwner: leaseOwner})
}

func (s *Service) failArchivalContractSyncTask(ctx context.Context, taskID int64, leaseOwner string, runErr error) error {
	return s.repository.FailArchivalTask(ctx, archivalTask{ID: taskID, LeaseOwner: leaseOwner}, runErr)
}

func (s *Service) advanceCompletedIncrementalRuns(ctx context.Context) error {
	const op = "syncpipeline.Service.advanceCompletedIncrementalRuns"
	if err := s.repository.CompleteReadyRuns(ctx); err != nil {
		return fmt.Errorf("%s: complete ready runs: %w", op, err)
	}
	return nil
}

func (s *Service) claimChunks(ctx context.Context, workerID string, limit int) ([]chunk, error) {
	return s.repository.ClaimChunks(ctx, workerID, limit)
}

func (s *Service) checkpointChunk(ctx context.Context, chunkID int64, leaseOwner string, cursorAfter int64, synced int) error {
	return s.repository.CheckpointChunk(ctx, chunk{ID: chunkID, LeaseOwner: leaseOwner}, cursorAfter, synced)
}

func (s *Service) completeChunk(ctx context.Context, chunkID int64, leaseOwner string) error {
	return s.repository.CompleteChunk(ctx, chunk{ID: chunkID, LeaseOwner: leaseOwner})
}

func (s *Service) failChunk(ctx context.Context, chunkID int64, leaseOwner string, runErr error) error {
	return s.repository.FailChunk(ctx, chunk{ID: chunkID, LeaseOwner: leaseOwner}, runErr)
}

func (s *Service) enqueueTenderParticipants(ctx context.Context, observations []syncmodel.TenderObservation) error {
	return s.repository.EnqueueTenderParticipants(ctx, observations)
}

func tenderObservations(result syncmodel.SyncPageResult) []syncmodel.TenderObservation {
	observations := append([]syncmodel.TenderObservation(nil), result.TenderObservations...)
	seen := make(map[int64]struct{}, len(observations))
	for _, observation := range observations {
		seen[observation.TrdBuyID] = struct{}{}
	}
	for _, id := range result.TrdBuyIDs {
		if _, exists := seen[id]; exists {
			continue
		}
		observations = append(observations, syncmodel.TenderObservation{TrdBuyID: id})
	}
	return observations
}

func (s *Service) claimTenderJobs(ctx context.Context, workerID string, limit int) ([]tenderJob, error) {
	return s.repository.ClaimTenderJobs(ctx, workerID, limit)
}

func (s *Service) completeTenderJob(ctx context.Context, trdBuyID int64, leaseOwner string) error {
	return s.repository.CompleteTenderJob(ctx, tenderJob{TrdBuyID: trdBuyID, LeaseOwner: leaseOwner})
}

func (s *Service) failTenderJob(ctx context.Context, trdBuyID int64, leaseOwner string, runErr error) error {
	return s.repository.FailTenderJob(ctx, tenderJob{TrdBuyID: trdBuyID, LeaseOwner: leaseOwner}, runErr)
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
