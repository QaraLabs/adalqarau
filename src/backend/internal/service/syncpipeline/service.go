package syncpipeline

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	contractEntityType      = "contract"
	archivalSyncStartYear   = 2016
	syncBufferDays          = 3
	maxArchivalPagesPerCall = 3
	defaultLease            = 15 * time.Minute
	defaultRetryDelay       = 10 * time.Minute

	modeIncremental = "incremental"
	modeBackfill    = "backfill"

	statusPending   = "pending"
	statusRunning   = "running"
	statusCompleted = "completed"
	statusError     = "error"
)

var errLeaseLost = errors.New("sync pipeline lease lost")

type ContractRepository interface {
	GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error)
	UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error
}

type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

type run struct {
	ID     int64
	Mode   string
	SyncTo time.Time
}

type chunk struct {
	ID          int64
	SyncFrom    time.Time
	SyncTo      time.Time
	CursorAfter int64
	LeaseOwner  string
}

type archivalTask struct {
	ID          int64
	FinYear     int32
	CursorAfter int64
	LeaseOwner  string
}

type tenderJob struct {
	TrdBuyID   int64
	LeaseOwner string
}

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

type Service struct {
	cfgRepo      ConfigRepository
	contractRepo ContractRepository
	txSource     TxSource
	queries      Queries
	queriesForTx func(pgx.Tx) Queries
	contractSvc  *contractservice.Service
}

func NewService(
	cfgRepo ConfigRepository,
	contractRepo ContractRepository,
	txSource TxSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
	contractSvc *contractservice.Service,
) *Service {
	return &Service{
		cfgRepo:      cfgRepo,
		contractRepo: contractRepo,
		txSource:     txSource,
		queries:      queries,
		queriesForTx: queriesForTx,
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

	chunks, err := s.claimChunks(
		ctx,
		workerID,
		businessCfg.ContractSyncWorkerCount,
		defaultLease,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: claim chunks: %w", op, err)
	}

	processed, err := s.processClaimedChunks(ctx, cfg, chunks)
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
	cfg config.Config,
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

	tasks, err := s.claimArchivalContractSyncTasks(
		ctx,
		workerID,
		limit,
		defaultLease,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: claim tasks: %w", op, err)
	}
	if len(tasks) == 0 {
		return 0, nil
	}

	return s.processClaimedArchivalTasks(ctx, cfg, tasks)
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

	jobs, err := s.claimTenderJobs(
		ctx,
		workerID,
		businessCfg.ContractSyncTenderWorkerCount,
		defaultLease,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: claim tender jobs: %w", op, err)
	}

	processed := 0
	if len(jobs) == 0 {
		return processed, nil
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	for _, job := range jobs {
		job := job
		wg.Add(1)
		go func() {
			defer wg.Done()

			completed, processErr := s.processTenderJob(ctx, cfg, job)
			if processErr != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = processErr
				}
				mu.Unlock()
				return
			}
			if !completed {
				return
			}

			mu.Lock()
			processed++
			mu.Unlock()
		}()
	}
	wg.Wait()

	if firstErr != nil {
		return processed, fmt.Errorf("%s: %w", op, firstErr)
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

	runID, err := s.createRun(ctx, mode, syncFrom.UTC(), syncTo.UTC())
	if err != nil {
		return 0, fmt.Errorf("%s: create run: %w", op, err)
	}

	chunks, err := s.enqueueChunks(ctx, runID, syncFrom.UTC(), syncTo.UTC(), chunkDays)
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
	chunk chunk,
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
			if err = s.completeChunk(ctx, chunk.ID, chunk.LeaseOwner); err != nil {
				return fmt.Errorf("%s: complete chunk: %w", op, err)
			}
			return nil
		}

		if err = s.enqueueTenderParticipants(ctx, result.TrdBuyIDs); err != nil {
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
	cfg config.Config,
	chunks []chunk,
) (int, error) {
	if len(chunks) == 0 {
		return 0, nil
	}

	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		processed int
		firstErr  error
	)
	for _, claimedChunk := range chunks {
		claimedChunk := claimedChunk
		wg.Add(1)
		go func() {
			defer wg.Done()

			if err := s.processChunk(ctx, cfg, claimedChunk); err != nil {
				logger.Error(ctx, "Contract sync chunk failed",
					slog.Int64("chunk_id", claimedChunk.ID),
					logger.WithError(err))
				if failErr := s.failChunk(ctx, claimedChunk.ID, claimedChunk.LeaseOwner, err); failErr != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = fmt.Errorf("fail chunk %d: %w", claimedChunk.ID, failErr)
					}
					mu.Unlock()
				}
				return
			}

			mu.Lock()
			processed++
			mu.Unlock()
		}()
	}
	wg.Wait()

	return processed, firstErr
}

func (s *Service) processArchivalContractTask(
	ctx context.Context,
	cfg config.Config,
	task archivalTask,
	maxPages int,
) (int, error) {
	pageProcessor := func(
		ctx context.Context,
		cfg config.Config,
		finYear int,
		cursorAfter int64,
	) (contractservice.SyncPageResult, error) {
		return s.contractSvc.FetchAndSaveArchivalContractsPage(ctx, cfg, finYear, cursorAfter)
	}

	processedPages, err := processArchivalContractTaskPages(
		ctx,
		cfg,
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
	if err != nil {
		return 0, err
	}

	if processedPages > 0 {
		logger.Info(ctx, "Archival contract sync task pages processed",
			slog.Int("task_id", int(task.ID)),
			slog.Int("pages", processedPages),
		)
	}

	return processedPages, nil
}

func (s *Service) processClaimedArchivalTasks(
	ctx context.Context,
	cfg config.Config,
	tasks []archivalTask,
) (int, error) {
	if len(tasks) == 0 {
		return 0, nil
	}

	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		processed int
		firstErr  error
	)
	for _, task := range tasks {
		task := task
		wg.Add(1)
		go func() {
			defer wg.Done()

			processedPages, err := s.processArchivalContractTask(
				ctx,
				cfg,
				task,
				maxArchivalPagesPerCall,
			)
			if err != nil {
				logger.Error(ctx, "Archival contract sync task failed",
					slog.Int64("task_id", task.ID),
					slog.Int64("fin_year", int64(task.FinYear)),
					logger.WithError(err))
				if failErr := s.failArchivalContractSyncTask(
					ctx,
					task.ID,
					task.LeaseOwner,
					err,
				); failErr != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = fmt.Errorf("fail task %d: %w", task.ID, failErr)
					}
					mu.Unlock()
				}
				return
			}

			mu.Lock()
			processed += processedPages
			mu.Unlock()
		}()
	}
	wg.Wait()

	return processed, firstErr
}

func (s *Service) processTenderJob(
	ctx context.Context,
	cfg config.Config,
	job tenderJob,
) (bool, error) {
	const op = "syncpipeline.Service.processTenderJob"

	if err := s.contractSvc.FetchAndSaveTenderParticipantsByTrdBuyID(
		ctx,
		cfg,
		job.TrdBuyID,
	); err != nil {
		logger.Warn(ctx, "Tender participant sync job failed",
			slog.Int64("trd_buy_id", job.TrdBuyID),
			logger.WithError(err))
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
	cfg config.Config,
	task archivalTask,
	maxPages int,
	fetchPageFn func(context.Context, config.Config, int, int64) (contractservice.SyncPageResult, error),
	enqueueTenderParticipantsFn func(context.Context, []int64) error,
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
		result, err := fetchPageFn(ctx, cfg, int(task.FinYear), cursorAfter)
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

		if err = enqueueTenderParticipantsFn(ctx, result.TrdBuyIDs); err != nil {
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

func (s *Service) ensureArchivalContractSyncTasks(
	ctx context.Context,
	startYear int,
	endYear int,
) error {
	if startYear > endYear {
		return nil
	}

	return s.queries.EnsureArchivalContractSyncTasks(ctx, db.EnsureArchivalContractSyncTasksParams{
		PendingStatus: statusPending,
		StartYear:     int32(startYear),
		EndYear:       int32(endYear),
	})
}

func (s *Service) claimArchivalContractSyncTasks(
	ctx context.Context,
	workerID string,
	limit int,
	lease time.Duration,
) ([]archivalTask, error) {
	const op = "syncpipeline.Service.claimArchivalContractSyncTasks"

	if limit <= 0 {
		return nil, nil
	}

	leaseOwner := newLeaseOwner(workerID)
	rows, err := s.queries.ClaimArchivalContractSyncTasks(
		ctx,
		db.ClaimArchivalContractSyncTasksParams{
			RunningStatus: statusRunning,
			LeaseOwner:    &leaseOwner,
			LeaseSeconds:  int32(lease.Seconds()),
			PendingStatus: statusPending,
			ErrorStatus:   statusError,
			Limit:         int32(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tasks := make([]archivalTask, 0, len(rows))
	for _, row := range rows {
		tasks = append(tasks, archivalTask{
			ID:          row.ID,
			FinYear:     row.FinYear,
			CursorAfter: row.CursorAfter,
			LeaseOwner:  leaseOwner,
		})
	}
	return tasks, nil
}

func (s *Service) checkpointArchivalContractSyncTask(
	ctx context.Context,
	taskID int64,
	leaseOwner string,
	cursorAfter int64,
	contractsSynced int,
) error {
	const op = "syncpipeline.Service.checkpointArchivalContractSyncTask"

	rows, err := s.queries.CheckpointArchivalContractSyncTask(
		ctx,
		db.CheckpointArchivalContractSyncTaskParams{
			ID:              taskID,
			CursorAfter:     cursorAfter,
			ContractsSynced: int32(contractsSynced),
			LeaseSeconds:    int32(defaultLease.Seconds()),
			RunningStatus:   statusRunning,
			LeaseOwner:      &leaseOwner,
		},
	)
	return requireLeaseUpdate(op, rows, err)
}

func (s *Service) releaseArchivalContractSyncTask(
	ctx context.Context,
	taskID int64,
	leaseOwner string,
) error {
	const op = "syncpipeline.Service.releaseArchivalContractSyncTask"

	rows, err := s.queries.ReleaseArchivalContractSyncTask(
		ctx,
		db.ReleaseArchivalContractSyncTaskParams{
			ID:            taskID,
			PendingStatus: statusPending,
			RunningStatus: statusRunning,
			LeaseOwner:    &leaseOwner,
		},
	)
	return requireLeaseUpdate(op, rows, err)
}

func (s *Service) completeArchivalContractSyncTask(
	ctx context.Context,
	taskID int64,
	leaseOwner string,
) error {
	const op = "syncpipeline.Service.completeArchivalContractSyncTask"

	rows, err := s.queries.CompleteArchivalContractSyncTask(
		ctx,
		db.CompleteArchivalContractSyncTaskParams{
			ID:            taskID,
			Status:        statusCompleted,
			RunningStatus: statusRunning,
			LeaseOwner:    &leaseOwner,
		},
	)
	return requireLeaseUpdate(op, rows, err)
}

func (s *Service) failArchivalContractSyncTask(
	ctx context.Context,
	taskID int64,
	leaseOwner string,
	runErr error,
) error {
	const op = "syncpipeline.Service.failArchivalContractSyncTask"

	errText := ""
	if runErr != nil {
		errText = runErr.Error()
	}

	rows, err := s.queries.FailArchivalContractSyncTask(ctx, db.FailArchivalContractSyncTaskParams{
		ID:                taskID,
		Status:            statusError,
		RetryDelaySeconds: int32(defaultRetryDelay.Seconds()),
		LastError:         &errText,
		LeaseOwner:        &leaseOwner,
		RunningStatus:     statusRunning,
	})
	return requireLeaseUpdate(op, rows, err)
}

func (s *Service) advanceCompletedIncrementalRuns(ctx context.Context) error {
	const op = "syncpipeline.Service.advanceCompletedIncrementalRuns"

	runs, err := s.completeReadyRuns(ctx)
	if err != nil {
		return fmt.Errorf("%s: complete ready runs: %w", op, err)
	}

	for _, run := range runs {
		if run.Mode != modeIncremental {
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

func (s *Service) createRun(
	ctx context.Context,
	mode string,
	syncFrom time.Time,
	syncTo time.Time,
) (int64, error) {
	const op = "syncpipeline.Service.createRun"

	id, err := s.queries.CreateContractSyncRun(ctx, db.CreateContractSyncRunParams{
		Mode:     mode,
		SyncFrom: timestamptz(syncFrom),
		SyncTo:   timestamptz(syncTo),
		Status:   statusPending,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	return id, nil
}

func (s *Service) enqueueChunks(
	ctx context.Context,
	runID int64,
	syncFrom time.Time,
	syncTo time.Time,
	chunkDays int,
) (int, error) {
	const op = "syncpipeline.Service.enqueueChunks"

	if chunkDays <= 0 {
		chunkDays = 1
	}
	if syncTo.Before(syncFrom) {
		return 0, fmt.Errorf("%s: sync_to before sync_from", op)
	}

	tx, err := s.txSource.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: begin: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := s.queriesForTx(tx)
	count := 0
	for chunkFrom := syncFrom; !chunkFrom.After(syncTo); {
		chunkTo := chunkFrom.AddDate(0, 0, chunkDays)
		if chunkTo.After(syncTo) {
			chunkTo = syncTo
		}

		err = queries.EnqueueContractSyncChunk(ctx, db.EnqueueContractSyncChunkParams{
			RunID:    runID,
			SyncFrom: timestamptz(chunkFrom),
			SyncTo:   timestamptz(chunkTo),
			Status:   statusPending,
		})
		if err != nil {
			return 0, fmt.Errorf("%s: insert chunk: %w", op, err)
		}
		count++
		if chunkTo.Equal(syncTo) {
			break
		}
		chunkFrom = chunkTo
	}

	if err = queries.MarkContractSyncRunRunning(ctx, db.MarkContractSyncRunRunningParams{
		ID:     runID,
		Status: statusRunning,
	}); err != nil {
		return 0, fmt.Errorf("%s: mark run running: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("%s: commit: %w", op, err)
	}

	return count, nil
}

func (s *Service) claimChunks(
	ctx context.Context,
	workerID string,
	limit int,
	lease time.Duration,
) ([]chunk, error) {
	const op = "syncpipeline.Service.claimChunks"

	if limit <= 0 {
		return nil, nil
	}

	leaseOwner := newLeaseOwner(workerID)
	rows, err := s.queries.ClaimContractSyncChunks(ctx, db.ClaimContractSyncChunksParams{
		RunningStatus: statusRunning,
		LeaseOwner:    &leaseOwner,
		LeaseSeconds:  int32(lease.Seconds()),
		PendingStatus: statusPending,
		ErrorStatus:   statusError,
		Limit:         int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	chunks := make([]chunk, 0, limit)
	for _, row := range rows {
		chunks = append(chunks, chunk{
			ID:          row.ID,
			SyncFrom:    row.SyncFrom.Time,
			SyncTo:      row.SyncTo.Time,
			CursorAfter: row.CursorAfter,
			LeaseOwner:  leaseOwner,
		})
	}
	return chunks, nil
}

func (s *Service) checkpointChunk(
	ctx context.Context,
	chunkID int64,
	leaseOwner string,
	cursorAfter int64,
	syncedCount int,
) error {
	const op = "syncpipeline.Service.checkpointChunk"

	rows, err := s.queries.CheckpointContractSyncChunk(ctx, db.CheckpointContractSyncChunkParams{
		ID:              chunkID,
		CursorAfter:     cursorAfter,
		ContractsSynced: int32(syncedCount),
		LeaseSeconds:    int32(defaultLease.Seconds()),
		RunningStatus:   statusRunning,
		LeaseOwner:      &leaseOwner,
	})
	return requireLeaseUpdate(op, rows, err)
}

func (s *Service) completeChunk(ctx context.Context, chunkID int64, leaseOwner string) error {
	const op = "syncpipeline.Service.completeChunk"

	rows, err := s.queries.CompleteContractSyncChunk(ctx, db.CompleteContractSyncChunkParams{
		ID:            chunkID,
		Status:        statusCompleted,
		RunningStatus: statusRunning,
		LeaseOwner:    &leaseOwner,
	})
	return requireLeaseUpdate(op, rows, err)
}

func (s *Service) failChunk(
	ctx context.Context,
	chunkID int64,
	leaseOwner string,
	runErr error,
) error {
	const op = "syncpipeline.Service.failChunk"

	errText := ""
	if runErr != nil {
		errText = runErr.Error()
	}

	rows, err := s.queries.FailContractSyncChunk(ctx, db.FailContractSyncChunkParams{
		ID:            chunkID,
		Status:        statusError,
		LastError:     &errText,
		RunningStatus: statusRunning,
		LeaseOwner:    &leaseOwner,
	})
	return requireLeaseUpdate(op, rows, err)
}

func (s *Service) completeReadyRuns(ctx context.Context) ([]run, error) {
	const op = "syncpipeline.Service.completeReadyRuns"

	rows, err := s.queries.CompleteReadyContractSyncRuns(
		ctx,
		db.CompleteReadyContractSyncRunsParams{
			CompletedStatus: statusCompleted,
			RunningStatus:   statusRunning,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	var runs []run
	for _, row := range rows {
		runs = append(runs, run{
			ID:     row.ID,
			Mode:   row.Mode,
			SyncTo: row.SyncTo.Time,
		})
	}
	return runs, nil
}

func (s *Service) enqueueTenderParticipants(ctx context.Context, trdBuyIDs []int64) error {
	const op = "syncpipeline.Service.enqueueTenderParticipants"

	if len(trdBuyIDs) == 0 {
		return nil
	}

	validIDs := make([]int64, 0, len(trdBuyIDs))
	for _, id := range trdBuyIDs {
		if id <= 0 {
			continue
		}
		validIDs = append(validIDs, id)
	}
	if len(validIDs) == 0 {
		return nil
	}

	if err := s.queries.EnqueueTenderParticipantSyncJobs(
		ctx,
		db.EnqueueTenderParticipantSyncJobsParams{
			TrdBuyIds:       validIDs,
			PendingStatus:   statusPending,
			CompletedStatus: statusCompleted,
			RunningStatus:   statusRunning,
		},
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Service) claimTenderJobs(
	ctx context.Context,
	workerID string,
	limit int,
	lease time.Duration,
) ([]tenderJob, error) {
	const op = "syncpipeline.Service.claimTenderJobs"

	if limit <= 0 {
		return nil, nil
	}

	leaseOwner := newLeaseOwner(workerID)
	rows, err := s.queries.ClaimTenderParticipantSyncJobs(
		ctx,
		db.ClaimTenderParticipantSyncJobsParams{
			RunningStatus: statusRunning,
			LeaseOwner:    &leaseOwner,
			LeaseSeconds:  int32(lease.Seconds()),
			Limit:         int32(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	jobs := make([]tenderJob, 0, len(rows))
	for _, row := range rows {
		jobs = append(jobs, tenderJob{
			TrdBuyID:   row.TrdBuyID,
			LeaseOwner: leaseOwner,
		})
	}
	return jobs, nil
}

func (s *Service) completeTenderJob(
	ctx context.Context,
	trdBuyID int64,
	leaseOwner string,
) error {
	const op = "syncpipeline.Service.completeTenderJob"

	rows, err := s.queries.CompleteTenderParticipantSyncJob(
		ctx,
		db.CompleteTenderParticipantSyncJobParams{
			TrdBuyID:      trdBuyID,
			Status:        statusCompleted,
			RunningStatus: statusRunning,
			LeaseOwner:    &leaseOwner,
		},
	)
	return requireLeaseUpdate(op, rows, err)
}

func (s *Service) failTenderJob(
	ctx context.Context,
	trdBuyID int64,
	leaseOwner string,
	runErr error,
) error {
	const op = "syncpipeline.Service.failTenderJob"

	if runErr == nil {
		runErr = errors.New("unknown tender participant sync error")
	}

	errText := runErr.Error()
	rows, err := s.queries.FailTenderParticipantSyncJob(ctx, db.FailTenderParticipantSyncJobParams{
		TrdBuyID:          trdBuyID,
		Status:            statusError,
		RetryDelaySeconds: int32(defaultRetryDelay.Seconds()),
		LastError:         &errText,
		RunningStatus:     statusRunning,
		LeaseOwner:        &leaseOwner,
	})
	return requireLeaseUpdate(op, rows, err)
}

func newLeaseOwner(workerID string) string {
	return workerID + ":" + uuid.NewString()
}

func requireLeaseUpdate(op string, rows int64, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if rows != 1 {
		return fmt.Errorf("%s: %w", op, errLeaseLost)
	}
	return nil
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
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
