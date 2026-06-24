package syncpipeline

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	ModeIncremental = "incremental"
	ModeBackfill    = "backfill"

	StatusPending   = "pending"
	StatusRunning   = "running"
	StatusCompleted = "completed"
	StatusError     = "error"
)

type Run struct {
	ID       int64
	Mode     string
	SyncFrom time.Time
	SyncTo   time.Time
}

type Chunk struct {
	ID          int64
	RunID       int64
	SyncFrom    time.Time
	SyncTo      time.Time
	CursorAfter int64
	Attempts    int
}

type TenderJob struct {
	TrdBuyID int64
	Attempts int
}

type Repository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
}

func (r *Repository) CreateRun(
	ctx context.Context,
	mode string,
	syncFrom time.Time,
	syncTo time.Time,
) (int64, error) {
	const op = "syncpipeline.Repository.CreateRun"

	id, err := r.queries.CreateContractSyncRun(ctx, db.CreateContractSyncRunParams{
		Mode:     mode,
		SyncFrom: timestamptz(syncFrom),
		SyncTo:   timestamptz(syncTo),
		Status:   StatusPending,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	return id, nil
}

func (r *Repository) EnqueueChunks(
	ctx context.Context,
	runID int64,
	syncFrom time.Time,
	syncTo time.Time,
	chunkDays int,
) (int, error) {
	const op = "syncpipeline.Repository.EnqueueChunks"

	if chunkDays <= 0 {
		chunkDays = 1
	}
	if syncTo.Before(syncFrom) {
		return 0, fmt.Errorf("%s: sync_to before sync_from", op)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: begin: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := r.queries.WithTx(tx)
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
			Status:   StatusPending,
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
		Status: StatusRunning,
	}); err != nil {
		return 0, fmt.Errorf("%s: mark run running: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("%s: commit: %w", op, err)
	}

	return count, nil
}

func (r *Repository) ClaimChunks(
	ctx context.Context,
	workerID string,
	limit int,
	lease time.Duration,
) ([]Chunk, error) {
	const op = "syncpipeline.Repository.ClaimChunks"

	if limit <= 0 {
		return nil, nil
	}

	rows, err := r.queries.ClaimContractSyncChunks(ctx, db.ClaimContractSyncChunksParams{
		RunningStatus: StatusRunning,
		LeaseOwner:    &workerID,
		LeaseSeconds:  int32(lease.Seconds()),
		PendingStatus: StatusPending,
		ErrorStatus:   StatusError,
		Limit:         int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	chunks := make([]Chunk, 0, limit)
	for _, row := range rows {
		chunks = append(chunks, Chunk{
			ID:          row.ID,
			RunID:       row.RunID,
			SyncFrom:    row.SyncFrom.Time,
			SyncTo:      row.SyncTo.Time,
			CursorAfter: row.CursorAfter,
			Attempts:    int(row.Attempts),
		})
	}
	return chunks, nil
}

func (r *Repository) CheckpointChunk(
	ctx context.Context,
	chunkID int64,
	cursorAfter int64,
	syncedCount int,
) error {
	const op = "syncpipeline.Repository.CheckpointChunk"

	err := r.queries.CheckpointContractSyncChunk(ctx, db.CheckpointContractSyncChunkParams{
		ID:              chunkID,
		CursorAfter:     cursorAfter,
		ContractsSynced: int32(syncedCount),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *Repository) CompleteChunk(ctx context.Context, chunkID int64) error {
	const op = "syncpipeline.Repository.CompleteChunk"

	err := r.queries.CompleteContractSyncChunk(ctx, db.CompleteContractSyncChunkParams{
		ID:     chunkID,
		Status: StatusCompleted,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *Repository) FailChunk(ctx context.Context, chunkID int64, runErr error) error {
	const op = "syncpipeline.Repository.FailChunk"

	errText := ""
	if runErr != nil {
		errText = runErr.Error()
	}

	err := r.queries.FailContractSyncChunk(ctx, db.FailContractSyncChunkParams{
		ID:        chunkID,
		Status:    StatusError,
		LastError: &errText,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *Repository) CompleteReadyRuns(ctx context.Context) ([]Run, error) {
	const op = "syncpipeline.Repository.CompleteReadyRuns"

	rows, err := r.queries.CompleteReadyContractSyncRuns(
		ctx,
		db.CompleteReadyContractSyncRunsParams{
			CompletedStatus: StatusCompleted,
			RunningStatus:   StatusRunning,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	var runs []Run
	for _, row := range rows {
		runs = append(runs, Run{
			ID:       row.ID,
			Mode:     row.Mode,
			SyncFrom: row.SyncFrom.Time,
			SyncTo:   row.SyncTo.Time,
		})
	}
	return runs, nil
}

func (r *Repository) EnqueueTenderParticipants(ctx context.Context, trdBuyIDs []int64) error {
	const op = "syncpipeline.Repository.EnqueueTenderParticipants"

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

	if err := r.queries.EnqueueTenderParticipantSyncJobs(
		ctx,
		db.EnqueueTenderParticipantSyncJobsParams{
			TrdBuyIds:       validIDs,
			PendingStatus:   StatusPending,
			CompletedStatus: StatusCompleted,
			RunningStatus:   StatusRunning,
		},
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *Repository) ClaimTenderJobs(
	ctx context.Context,
	workerID string,
	limit int,
	lease time.Duration,
) ([]TenderJob, error) {
	const op = "syncpipeline.Repository.ClaimTenderJobs"

	if limit <= 0 {
		return nil, nil
	}

	rows, err := r.queries.ClaimTenderParticipantSyncJobs(
		ctx,
		db.ClaimTenderParticipantSyncJobsParams{
			RunningStatus: StatusRunning,
			LeaseOwner:    &workerID,
			LeaseSeconds:  int32(lease.Seconds()),
			PendingStatus: StatusPending,
			ErrorStatus:   StatusError,
			Limit:         int32(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	jobs := make([]TenderJob, 0, limit)
	for _, row := range rows {
		jobs = append(jobs, TenderJob{
			TrdBuyID: row.TrdBuyID,
			Attempts: int(row.Attempts),
		})
	}
	return jobs, nil
}

func (r *Repository) CompleteTenderJob(ctx context.Context, trdBuyID int64) error {
	const op = "syncpipeline.Repository.CompleteTenderJob"

	err := r.queries.CompleteTenderParticipantSyncJob(
		ctx,
		db.CompleteTenderParticipantSyncJobParams{
			TrdBuyID: trdBuyID,
			Status:   StatusCompleted,
		},
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *Repository) FailTenderJob(ctx context.Context, trdBuyID int64, runErr error) error {
	const op = "syncpipeline.Repository.FailTenderJob"

	if runErr == nil {
		runErr = errors.New("unknown tender participant sync error")
	}

	errText := runErr.Error()
	err := r.queries.FailTenderParticipantSyncJob(ctx, db.FailTenderParticipantSyncJobParams{
		TrdBuyID:  trdBuyID,
		Status:    StatusError,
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
