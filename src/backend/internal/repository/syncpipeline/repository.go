package syncpipeline

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/syncpipeline"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	statusPending   = "pending"
	statusRunning   = "running"
	statusCompleted = "completed"
	statusError     = "error"
	defaultLease    = 15 * time.Minute
	defaultRetry    = 10 * time.Minute
)

type txSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

type Repository struct {
	txSource     txSource
	queries      Queries
	queriesForTx func(pgx.Tx) Queries
}

func NewRepository(txSource txSource, queries Queries, queriesForTx func(pgx.Tx) Queries) *Repository {
	return &Repository{txSource: txSource, queries: queries, queriesForTx: queriesForTx}
}

func (r *Repository) EnqueueRange(ctx context.Context, mode model.RunMode, syncFrom, syncTo time.Time, chunkDays int) (int64, int, error) {
	const op = "syncpipeline.Repository.EnqueueRange"
	if chunkDays <= 0 {
		chunkDays = 1
	}
	if syncTo.Before(syncFrom) {
		return 0, 0, fmt.Errorf("%s: sync_to before sync_from", op)
	}
	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("%s: begin: %w", op, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := r.queriesForTx(tx)
	if mode == model.RunModeIncremental {
		if _, err = tx.Exec(ctx, "LOCK TABLE contract_sync_runs IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return 0, 0, fmt.Errorf("%s: lock runs: %w", op, err)
		}
		active, activeErr := q.HasActiveIncrementalContractSyncRun(ctx)
		if activeErr != nil {
			return 0, 0, fmt.Errorf("%s: check active run: %w", op, activeErr)
		}
		if active {
			return 0, 0, nil
		}
	}
	syncFrom = calendarDate(syncFrom)
	syncTo = calendarDate(syncTo)
	runID, err := q.CreateContractSyncRun(ctx, db.CreateContractSyncRunParams{
		Mode: string(mode), SyncFrom: timestamptz(syncFrom.UTC()), SyncTo: timestamptz(syncTo.UTC()), Status: statusPending,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("%s: create run: %w", op, err)
	}
	count := 0
	err = forEachCalendarChunk(syncFrom, syncTo, chunkDays, func(chunkFrom, chunkTo time.Time) error {
		if err = q.EnqueueContractSyncChunk(ctx, db.EnqueueContractSyncChunkParams{RunID: runID, SyncFrom: timestamptz(chunkFrom), SyncTo: timestamptz(chunkTo), Status: statusPending}); err != nil {
			return err
		}
		count++
		return nil
	})
	if err != nil {
		return 0, 0, fmt.Errorf("%s: insert chunk: %w", op, err)
	}
	if err = q.MarkContractSyncRunRunning(ctx, db.MarkContractSyncRunRunningParams{ID: runID, Status: statusRunning}); err != nil {
		return 0, 0, fmt.Errorf("%s: mark run running: %w", op, err)
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, 0, fmt.Errorf("%s: commit: %w", op, err)
	}
	return runID, count, nil
}

func (r *Repository) EnsureArchivalTasks(ctx context.Context, startYear, endYear int) error {
	if startYear > endYear {
		return nil
	}
	return r.queries.EnsureArchivalContractSyncTasks(ctx, db.EnsureArchivalContractSyncTasksParams{PendingStatus: statusPending, StartYear: int32(startYear), EndYear: int32(endYear)})
}

func (r *Repository) ClaimArchivalTasks(ctx context.Context, workerID string, limit int) ([]model.ArchivalTask, error) {
	if limit <= 0 {
		return nil, nil
	}
	owner := newLeaseOwner(workerID)
	rows, err := r.queries.ClaimArchivalContractSyncTasks(ctx, db.ClaimArchivalContractSyncTasksParams{
		RunningStatus: statusRunning, LeaseOwner: &owner, LeaseSeconds: int32(defaultLease.Seconds()), PendingStatus: statusPending, ErrorStatus: statusError, Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("claim archival contract sync tasks: %w", err)
	}
	result := make([]model.ArchivalTask, 0, len(rows))
	for _, row := range rows {
		result = append(result, model.ArchivalTask{ID: row.ID, FinYear: row.FinYear, CursorAfter: row.CursorAfter, LeaseOwner: owner})
	}
	return result, nil
}

func (r *Repository) CheckpointArchivalTask(ctx context.Context, task model.ArchivalTask, cursorAfter int64, synced int) error {
	rows, err := r.queries.CheckpointArchivalContractSyncTask(ctx, db.CheckpointArchivalContractSyncTaskParams{
		ID: task.ID, CursorAfter: cursorAfter, ContractsSynced: int32(synced), LeaseSeconds: int32(defaultLease.Seconds()), RunningStatus: statusRunning, LeaseOwner: &task.LeaseOwner,
	})
	return requireLeaseUpdate("checkpoint archival contract sync task", rows, err)
}

func (r *Repository) ReleaseArchivalTask(ctx context.Context, task model.ArchivalTask) error {
	rows, err := r.queries.ReleaseArchivalContractSyncTask(ctx, db.ReleaseArchivalContractSyncTaskParams{ID: task.ID, PendingStatus: statusPending, RunningStatus: statusRunning, LeaseOwner: &task.LeaseOwner})
	return requireLeaseUpdate("release archival contract sync task", rows, err)
}

func (r *Repository) CompleteArchivalTask(ctx context.Context, task model.ArchivalTask) error {
	rows, err := r.queries.CompleteArchivalContractSyncTask(ctx, db.CompleteArchivalContractSyncTaskParams{ID: task.ID, Status: statusCompleted, RunningStatus: statusRunning, LeaseOwner: &task.LeaseOwner})
	return requireLeaseUpdate("complete archival contract sync task", rows, err)
}

func (r *Repository) FailArchivalTask(ctx context.Context, task model.ArchivalTask, runErr error) error {
	text := errorText(runErr)
	rows, err := r.queries.FailArchivalContractSyncTask(ctx, db.FailArchivalContractSyncTaskParams{
		ID: task.ID, Status: statusError, RetryDelaySeconds: int32(defaultRetry.Seconds()), LastError: &text, LeaseOwner: &task.LeaseOwner, RunningStatus: statusRunning,
	})
	return requireLeaseUpdate("fail archival contract sync task", rows, err)
}

func (r *Repository) ClaimChunks(ctx context.Context, workerID string, limit int) ([]model.Chunk, error) {
	if limit <= 0 {
		return nil, nil
	}
	owner := newLeaseOwner(workerID)
	rows, err := r.queries.ClaimContractSyncChunks(ctx, db.ClaimContractSyncChunksParams{
		RunningStatus: statusRunning, LeaseOwner: &owner, LeaseSeconds: int32(defaultLease.Seconds()), PendingStatus: statusPending, ErrorStatus: statusError, Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("claim contract sync chunks: %w", err)
	}
	result := make([]model.Chunk, 0, len(rows))
	for _, row := range rows {
		result = append(result, model.Chunk{ID: row.ID, SyncFrom: row.SyncFrom.Time, SyncTo: row.SyncTo.Time, CursorAfter: row.CursorAfter, LeaseOwner: owner})
	}
	return result, nil
}

func (r *Repository) CheckpointChunk(ctx context.Context, chunk model.Chunk, cursorAfter int64, synced int) error {
	rows, err := r.queries.CheckpointContractSyncChunk(ctx, db.CheckpointContractSyncChunkParams{
		ID: chunk.ID, CursorAfter: cursorAfter, ContractsSynced: int32(synced), LeaseSeconds: int32(defaultLease.Seconds()), RunningStatus: statusRunning, LeaseOwner: &chunk.LeaseOwner,
	})
	return requireLeaseUpdate("checkpoint contract sync chunk", rows, err)
}

func (r *Repository) CompleteChunk(ctx context.Context, chunk model.Chunk) error {
	rows, err := r.queries.CompleteContractSyncChunk(ctx, db.CompleteContractSyncChunkParams{ID: chunk.ID, Status: statusCompleted, RunningStatus: statusRunning, LeaseOwner: &chunk.LeaseOwner})
	return requireLeaseUpdate("complete contract sync chunk", rows, err)
}

func (r *Repository) ReleaseChunk(ctx context.Context, chunk model.Chunk) error {
	rows, err := r.queries.ReleaseContractSyncChunk(ctx, db.ReleaseContractSyncChunkParams{ID: chunk.ID, PendingStatus: statusPending, RunningStatus: statusRunning, LeaseOwner: &chunk.LeaseOwner})
	return requireLeaseUpdate("release contract sync chunk", rows, err)
}

func (r *Repository) FailChunk(ctx context.Context, chunk model.Chunk, runErr error) error {
	text := errorText(runErr)
	rows, err := r.queries.FailContractSyncChunk(ctx, db.FailContractSyncChunkParams{
		ID: chunk.ID, Status: statusError, RetryDelaySeconds: int32(defaultRetry.Seconds()),
		RetryAfterSeconds: retryAfterSeconds(runErr), Terminal: !isRetryable(runErr), LastError: &text,
		RunningStatus: statusRunning, LeaseOwner: &chunk.LeaseOwner,
	})
	return requireLeaseUpdate("fail contract sync chunk", rows, err)
}

func (r *Repository) CompleteReadyRuns(ctx context.Context) error {
	if err := r.queries.CompleteReadyContractSyncRuns(ctx, db.CompleteReadyContractSyncRunsParams{
		CompletedStatus: statusCompleted,
		RunningStatus:   statusRunning,
		ErrorStatus:     statusError,
		PendingStatus:   statusPending,
	}); err != nil {
		return fmt.Errorf("complete ready contract sync runs: %w", err)
	}
	return nil
}

func (r *Repository) EnqueueTenderParticipants(ctx context.Context, observations []model.TenderObservation) error {
	ids := make([]int64, 0, len(observations))
	observedAt := make([]pgtype.Timestamptz, 0, len(observations))
	positions := make(map[int64]int, len(observations))
	for _, observation := range observations {
		if observation.TrdBuyID > 0 {
			if position, exists := positions[observation.TrdBuyID]; exists {
				if observedAt[position].Time.Before(observation.ObservedAt) {
					observedAt[position] = nullableTimestamptz(observation.ObservedAt)
				}
				continue
			}
			positions[observation.TrdBuyID] = len(ids)
			ids = append(ids, observation.TrdBuyID)
			observedAt = append(observedAt, nullableTimestamptz(observation.ObservedAt))
		}
	}
	if len(ids) == 0 {
		return nil
	}
	if err := r.queries.EnqueueTenderParticipantSyncJobs(ctx, db.EnqueueTenderParticipantSyncJobsParams{
		TrdBuyIds: ids, ObservedAts: observedAt, PendingStatus: statusPending,
		CompletedStatus: statusCompleted, ErrorStatus: statusError,
	}); err != nil {
		return fmt.Errorf("enqueue tender participant sync jobs: %w", err)
	}
	return nil
}

func (r *Repository) ClaimTenderJobs(ctx context.Context, workerID string, limit int) ([]model.TenderJob, error) {
	if limit <= 0 {
		return nil, nil
	}
	owner := newLeaseOwner(workerID)
	rows, err := r.queries.ClaimTenderParticipantSyncJobs(ctx, db.ClaimTenderParticipantSyncJobsParams{RunningStatus: statusRunning, LeaseOwner: &owner, LeaseSeconds: int32(defaultLease.Seconds()), Limit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("claim tender participant sync jobs: %w", err)
	}
	result := make([]model.TenderJob, 0, len(rows))
	for _, row := range rows {
		result = append(result, model.TenderJob{TrdBuyID: row.TrdBuyID, LeaseOwner: owner})
	}
	return result, nil
}

func (r *Repository) CompleteTenderJob(ctx context.Context, job model.TenderJob) error {
	rows, err := r.queries.CompleteTenderParticipantSyncJob(ctx, db.CompleteTenderParticipantSyncJobParams{TrdBuyID: job.TrdBuyID, Status: statusCompleted, RunningStatus: statusRunning, LeaseOwner: &job.LeaseOwner})
	return requireLeaseUpdate("complete tender participant sync job", rows, err)
}

func (r *Repository) FailTenderJob(ctx context.Context, job model.TenderJob, runErr error) error {
	if runErr == nil {
		runErr = errors.New("unknown tender participant sync error")
	}
	text := runErr.Error()
	rows, err := r.queries.FailTenderParticipantSyncJob(ctx, db.FailTenderParticipantSyncJobParams{
		TrdBuyID: job.TrdBuyID, Status: statusError, RetryDelaySeconds: int32(defaultRetry.Seconds()),
		RetryAfterSeconds: retryAfterSeconds(runErr), Terminal: !isRetryable(runErr), LastError: &text,
		RunningStatus: statusRunning, LeaseOwner: &job.LeaseOwner,
	})
	return requireLeaseUpdate("fail tender participant sync job", rows, err)
}

func newLeaseOwner(workerID string) string { return workerID + ":" + uuid.NewString() }

func requireLeaseUpdate(op string, rows int64, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if rows != 1 {
		return fmt.Errorf("%s: %w", op, model.ErrLeaseLost)
	}
	return nil
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func isRetryable(err error) bool {
	var classified interface{ Retryable() bool }
	return !errors.As(err, &classified) || classified.Retryable()
}

func retryAfterSeconds(err error) int32 {
	var classified interface{ RetryAfter() time.Duration }
	if !errors.As(err, &classified) || classified.RetryAfter() <= 0 {
		return 0
	}
	return int32(min(classified.RetryAfter()/time.Second, time.Duration(math.MaxInt32)))
}

func timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func nullableTimestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: !value.IsZero()}
}

func calendarDate(value time.Time) time.Time {
	value = value.UTC()
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func forEachCalendarChunk(syncFrom, syncTo time.Time, chunkDays int, visit func(time.Time, time.Time) error) error {
	for chunkFrom := calendarDate(syncFrom); !chunkFrom.After(calendarDate(syncTo)); {
		chunkTo := chunkFrom.AddDate(0, 0, chunkDays-1)
		if end := calendarDate(syncTo); chunkTo.After(end) {
			chunkTo = end
		}
		if err := visit(chunkFrom, chunkTo); err != nil {
			return err
		}
		chunkFrom = chunkTo.AddDate(0, 0, 1)
	}
	return nil
}
