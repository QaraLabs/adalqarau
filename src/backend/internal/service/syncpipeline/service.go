package syncpipeline

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	contractEntityType      = "contract"
	archivalSyncStartYear   = 2016
	syncBufferDays          = 3
	maxArchivalPagesPerCall = 3
	defaultLease            = 15 * time.Minute
	indicatorRecomputeLease = 3 * time.Hour

	modeIncremental = "incremental"
	modeBackfill    = "backfill"

	statusPending   = "pending"
	statusRunning   = "running"
	statusCompleted = "completed"
	statusError     = "error"
)

type ContractRepository interface {
	GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error)
	UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error
}

type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

type IndicatorProcessor interface {
	Process(ctx context.Context) error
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
}

type archivalTask struct {
	ID          int64
	FinYear     int32
	CursorAfter int64
}

type Service struct {
	cfgRepo      ConfigRepository
	contractRepo ContractRepository
	pool         *pgxpool.Pool
	queries      *db.Queries
	contractSvc  *contractservice.Service
	processors   []IndicatorProcessor
}

func NewService(
	cfgRepo ConfigRepository,
	contractRepo ContractRepository,
	pool *pgxpool.Pool,
	queries *db.Queries,
	contractSvc *contractservice.Service,
	processors []IndicatorProcessor,
) *Service {
	if queries == nil && pool != nil {
		queries = db.New(pool)
	}
	return &Service{
		cfgRepo:      cfgRepo,
		contractRepo: contractRepo,
		pool:         pool,
		queries:      queries,
		contractSvc:  contractSvc,
		processors:   append([]IndicatorProcessor(nil), processors...),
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

	processed := 0
	for _, chunk := range chunks {
		if err = s.processChunk(ctx, cfg, chunk); err != nil {
			logger.Error(ctx, "Contract sync chunk failed",
				slog.Int64("chunk_id", chunk.ID),
				logger.WithError(err))
			if failErr := s.failChunk(ctx, chunk.ID, err); failErr != nil {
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

	processed := 0
	for _, task := range tasks {
		processedPages, processErr := s.processArchivalContractTask(
			ctx,
			cfg,
			task,
			maxArchivalPagesPerCall,
		)
		if processErr != nil {
			logger.Error(ctx, "Archival contract sync task failed",
				slog.Int64("task_id", task.ID),
				slog.Int64("fin_year", int64(task.FinYear)),
				logger.WithError(processErr))
			if failErr := s.failArchivalContractSyncTask(
				ctx,
				task.ID,
				workerID,
				processErr,
			); failErr != nil {
				return processed, fmt.Errorf("%s: fail task %d: %w", op, task.ID, failErr)
			}
			continue
		}
		processed += processedPages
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
	for _, job := range jobs {
		if err = s.contractSvc.FetchAndSaveTenderParticipantsByTrdBuyID(
			ctx,
			cfg,
			job.TrdBuyID,
		); err != nil {
			logger.Warn(ctx, "Tender participant sync job failed",
				slog.Int64("trd_buy_id", job.TrdBuyID),
				logger.WithError(err))
			if failErr := s.failTenderJob(ctx, job.TrdBuyID, err); failErr != nil {
				return processed, fmt.Errorf("%s: fail tender job: %w", op, failErr)
			}
			continue
		}
		if err = s.completeTenderJob(ctx, job.TrdBuyID); err != nil {
			return processed, fmt.Errorf("%s: complete tender job: %w", op, err)
		}
		processed++
	}

	return processed, nil
}

func (s *Service) ProcessIndicatorRecomputeTasksOnce(
	ctx context.Context,
	workerID string,
) (int, error) {
	const op = "syncpipeline.Service.ProcessIndicatorRecomputeTasksOnce"

	if s.queries == nil {
		return 0, nil
	}

	businessCfg, err := s.BusinessConfig(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	if !businessCfg.ContractSyncPipelineEnabled {
		return 0, nil
	}
	if !businessCfg.ContractSyncIndicatorRecomputeEnabled {
		return 0, nil
	}

	hasActiveBackfill, err := s.queries.HasActiveContractBackfill(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: check active contract backfill: %w", op, err)
	}
	if hasActiveBackfill {
		logger.Info(ctx, "Indicator recompute deferred: contract backfill is running")
		return 0, nil
	}

	limit := businessCfg.ContractSyncWorkerCount
	if limit <= 0 {
		limit = 1
	}

	tasks, err := s.queries.ClaimIndicatorRecomputeTasks(
		ctx,
		db.ClaimIndicatorRecomputeTasksParams{
			RunningStatus: statusRunning,
			LeaseOwner:    &workerID,
			LeaseSeconds:  int32(indicatorRecomputeLease.Seconds()),
			PendingStatus: statusPending,
			ErrorStatus:   statusError,
			Limit:         int32(limit),
		},
	)
	if err != nil {
		return 0, fmt.Errorf("%s: claim tasks: %w", op, err)
	}
	if len(tasks) == 0 {
		return 0, nil
	}

	rootContractIDs := make([]int64, 0, len(tasks))
	contractCount := 0
	for _, task := range tasks {
		rootContractIDs = append(rootContractIDs, task.RootContractID)
		contractCount += len(task.ContractIds)
	}

	if err = s.processIndicatorFallback(ctx); err != nil {
		errText := err.Error()
		logger.Error(ctx, "Indicator recompute batch failed",
			slog.Int("tasks", len(tasks)),
			slog.Int("contracts", contractCount),
			logger.WithError(err))
		failErr := s.queries.FailIndicatorRecomputeTasks(
			ctx,
			db.FailIndicatorRecomputeTasksParams{
				RootContractIds: rootContractIDs,
				Status:          statusError,
				LastError:       &errText,
				LeaseOwner:      &workerID,
				RunningStatus:   statusRunning,
			},
		)
		if failErr != nil {
			return 0, fmt.Errorf("%s: fail tasks: %w", op, failErr)
		}
		return 0, fmt.Errorf("%s: process indicators: %w", op, err)
	}

	if _, err = s.queries.CompleteIndicatorRecomputeTasks(
		ctx,
		db.CompleteIndicatorRecomputeTasksParams{
			RootContractIds: rootContractIDs,
			Status:          statusCompleted,
			LeaseOwner:      &workerID,
			RunningStatus:   statusRunning,
		},
	); err != nil {
		return 0, fmt.Errorf("%s: complete tasks: %w", op, err)
	}
	if err = s.queries.ReleasePendingIndicatorRecomputeTaskLeases(
		ctx,
		db.ReleasePendingIndicatorRecomputeTaskLeasesParams{
			RootContractIds: rootContractIDs,
			PendingStatus:   statusPending,
			LeaseOwner:      &workerID,
		},
	); err != nil {
		return 0, fmt.Errorf("%s: release pending task leases: %w", op, err)
	}

	logger.Info(ctx, "Indicator recompute batch completed",
		slog.Int("tasks", len(tasks)),
		slog.Int("contracts", contractCount))

	return len(tasks), nil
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

func (s *Service) processIndicatorFallback(ctx context.Context) error {
	const op = "syncpipeline.Service.processIndicatorFallback"

	for _, processor := range s.processors {
		if processor == nil {
			continue
		}
		if err := processor.Process(ctx); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	return nil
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
			if err = s.completeChunk(ctx, chunk.ID); err != nil {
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
			result.NextCursor,
			result.Synced,
		); err != nil {
			return fmt.Errorf("%s: checkpoint chunk: %w", op, err)
		}

		cursorAfter = result.NextCursor
	}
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
		s.checkpointArchivalContractSyncTask,
		s.completeArchivalContractSyncTask,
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

func processArchivalContractTaskPages(
	ctx context.Context,
	cfg config.Config,
	task archivalTask,
	maxPages int,
	fetchPageFn func(context.Context, config.Config, int, int64) (contractservice.SyncPageResult, error),
	enqueueTenderParticipantsFn func(context.Context, []int64) error,
	checkpointFn func(context.Context, int64, int64, int) error,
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
		StartYear: int32(startYear),
		EndYear:   int32(endYear),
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

	rows, err := s.queries.ClaimArchivalContractSyncTasks(
		ctx,
		db.ClaimArchivalContractSyncTasksParams{
			RunningStatus: statusRunning,
			LeaseOwner:    &workerID,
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
		})
	}
	return tasks, nil
}

func (s *Service) checkpointArchivalContractSyncTask(
	ctx context.Context,
	taskID int64,
	cursorAfter int64,
	contractsSynced int,
) error {
	const op = "syncpipeline.Service.checkpointArchivalContractSyncTask"

	err := s.queries.CheckpointArchivalContractSyncTask(
		ctx,
		db.CheckpointArchivalContractSyncTaskParams{
			ID:              taskID,
			CursorAfter:     cursorAfter,
			ContractsSynced: int32(contractsSynced),
		},
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Service) completeArchivalContractSyncTask(ctx context.Context, taskID int64) error {
	const op = "syncpipeline.Service.completeArchivalContractSyncTask"

	err := s.queries.CompleteArchivalContractSyncTask(
		ctx,
		db.CompleteArchivalContractSyncTaskParams{
			ID:     taskID,
			Status: statusCompleted,
		},
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Service) failArchivalContractSyncTask(
	ctx context.Context,
	taskID int64,
	workerID string,
	runErr error,
) error {
	const op = "syncpipeline.Service.failArchivalContractSyncTask"

	errText := ""
	if runErr != nil {
		errText = runErr.Error()
	}

	err := s.queries.FailArchivalContractSyncTask(ctx, db.FailArchivalContractSyncTaskParams{
		ID:            taskID,
		Status:        statusError,
		LastError:     &errText,
		LeaseOwner:    &workerID,
		RunningStatus: statusRunning,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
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

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: begin: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := s.queries.WithTx(tx)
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

	rows, err := s.queries.ClaimContractSyncChunks(ctx, db.ClaimContractSyncChunksParams{
		RunningStatus: statusRunning,
		LeaseOwner:    &workerID,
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
		})
	}
	return chunks, nil
}

func (s *Service) checkpointChunk(
	ctx context.Context,
	chunkID int64,
	cursorAfter int64,
	syncedCount int,
) error {
	const op = "syncpipeline.Service.checkpointChunk"

	err := s.queries.CheckpointContractSyncChunk(ctx, db.CheckpointContractSyncChunkParams{
		ID:              chunkID,
		CursorAfter:     cursorAfter,
		ContractsSynced: int32(syncedCount),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Service) completeChunk(ctx context.Context, chunkID int64) error {
	const op = "syncpipeline.Service.completeChunk"

	err := s.queries.CompleteContractSyncChunk(ctx, db.CompleteContractSyncChunkParams{
		ID:     chunkID,
		Status: statusCompleted,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Service) failChunk(ctx context.Context, chunkID int64, runErr error) error {
	const op = "syncpipeline.Service.failChunk"

	errText := ""
	if runErr != nil {
		errText = runErr.Error()
	}

	err := s.queries.FailContractSyncChunk(ctx, db.FailContractSyncChunkParams{
		ID:        chunkID,
		Status:    statusError,
		LastError: &errText,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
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
) ([]db.ClaimTenderParticipantSyncJobsRow, error) {
	const op = "syncpipeline.Service.claimTenderJobs"

	if limit <= 0 {
		return nil, nil
	}

	rows, err := s.queries.ClaimTenderParticipantSyncJobs(
		ctx,
		db.ClaimTenderParticipantSyncJobsParams{
			RunningStatus: statusRunning,
			LeaseOwner:    &workerID,
			LeaseSeconds:  int32(lease.Seconds()),
			PendingStatus: statusPending,
			ErrorStatus:   statusError,
			Limit:         int32(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return rows, nil
}

func (s *Service) completeTenderJob(ctx context.Context, trdBuyID int64) error {
	const op = "syncpipeline.Service.completeTenderJob"

	err := s.queries.CompleteTenderParticipantSyncJob(
		ctx,
		db.CompleteTenderParticipantSyncJobParams{
			TrdBuyID: trdBuyID,
			Status:   statusCompleted,
		},
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Service) failTenderJob(ctx context.Context, trdBuyID int64, runErr error) error {
	const op = "syncpipeline.Service.failTenderJob"

	if runErr == nil {
		runErr = errors.New("unknown tender participant sync error")
	}

	errText := runErr.Error()
	err := s.queries.FailTenderParticipantSyncJob(ctx, db.FailTenderParticipantSyncJobParams{
		TrdBuyID:  trdBuyID,
		Status:    statusError,
		LastError: &errText,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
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
