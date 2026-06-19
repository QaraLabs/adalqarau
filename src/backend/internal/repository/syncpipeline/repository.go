package syncpipeline

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CreateRun(
	ctx context.Context,
	mode string,
	syncFrom time.Time,
	syncTo time.Time,
) (int64, error) {
	const op = "syncpipeline.Repository.CreateRun"

	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO contract_sync_runs (mode, sync_from, sync_to, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, mode, syncFrom, syncTo, StatusPending).Scan(&id)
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

	count := 0
	for chunkFrom := syncFrom; !chunkFrom.After(syncTo); {
		chunkTo := chunkFrom.AddDate(0, 0, chunkDays)
		if chunkTo.After(syncTo) {
			chunkTo = syncTo
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO contract_sync_chunks (run_id, sync_from, sync_to, status)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (run_id, sync_from, sync_to) DO NOTHING
		`, runID, chunkFrom, chunkTo, StatusPending)
		if err != nil {
			return 0, fmt.Errorf("%s: insert chunk: %w", op, err)
		}
		count++
		if chunkTo.Equal(syncTo) {
			break
		}
		chunkFrom = chunkTo
	}

	if _, err = tx.Exec(ctx, `
		UPDATE contract_sync_runs
		SET status = $2, updated_at = NOW()
		WHERE id = $1
	`, runID, StatusRunning); err != nil {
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

	rows, err := r.pool.Query(ctx, `
		WITH picked AS (
			SELECT id
			FROM contract_sync_chunks
			WHERE status IN ($1, $2)
				OR (status = $3 AND leased_until < NOW())
			ORDER BY id
			LIMIT $4
			FOR UPDATE SKIP LOCKED
		)
		UPDATE contract_sync_chunks c
		SET status = $3,
			attempts = c.attempts + 1,
			lease_owner = $5,
			leased_until = NOW() + make_interval(secs => $6::int),
			updated_at = NOW()
		FROM picked
		WHERE c.id = picked.id
		RETURNING c.id, c.run_id, c.sync_from, c.sync_to, c.cursor_after, c.attempts
	`, StatusPending, StatusError, StatusRunning, limit, workerID, int(lease.Seconds()))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	chunks := make([]Chunk, 0, limit)
	for rows.Next() {
		var chunk Chunk
		if err = rows.Scan(
			&chunk.ID,
			&chunk.RunID,
			&chunk.SyncFrom,
			&chunk.SyncTo,
			&chunk.CursorAfter,
			&chunk.Attempts,
		); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}
		chunks = append(chunks, chunk)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows: %w", op, err)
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

	_, err := r.pool.Exec(ctx, `
		UPDATE contract_sync_chunks
		SET cursor_after = $2,
			contracts_synced = contracts_synced + $3,
			leased_until = NOW() + interval '15 minutes',
			updated_at = NOW()
		WHERE id = $1
	`, chunkID, cursorAfter, syncedCount)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *Repository) CompleteChunk(ctx context.Context, chunkID int64) error {
	const op = "syncpipeline.Repository.CompleteChunk"

	_, err := r.pool.Exec(ctx, `
		UPDATE contract_sync_chunks
		SET status = $2,
			lease_owner = NULL,
			leased_until = NULL,
			completed_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`, chunkID, StatusCompleted)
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

	_, err := r.pool.Exec(ctx, `
		UPDATE contract_sync_chunks
		SET status = $2,
			lease_owner = NULL,
			leased_until = NULL,
			last_error = $3,
			updated_at = NOW()
		WHERE id = $1
	`, chunkID, StatusError, errText)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *Repository) CompleteReadyRuns(ctx context.Context) ([]Run, error) {
	const op = "syncpipeline.Repository.CompleteReadyRuns"

	rows, err := r.pool.Query(ctx, `
		WITH ready AS (
			SELECT r.id
			FROM contract_sync_runs r
			WHERE r.status = $1
			  AND EXISTS (
				  SELECT 1 FROM contract_sync_chunks c WHERE c.run_id = r.id
			  )
			  AND NOT EXISTS (
				  SELECT 1 FROM contract_sync_chunks c
				  WHERE c.run_id = r.id AND c.status <> $2
			  )
			FOR UPDATE SKIP LOCKED
		)
		UPDATE contract_sync_runs r
		SET status = $2,
			completed_at = NOW(),
			updated_at = NOW()
		FROM ready
		WHERE r.id = ready.id
		RETURNING r.id, r.mode, r.sync_from, r.sync_to
	`, StatusRunning, StatusCompleted)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var runs []Run
	for rows.Next() {
		var run Run
		if err = rows.Scan(&run.ID, &run.Mode, &run.SyncFrom, &run.SyncTo); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}
		runs = append(runs, run)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows: %w", op, err)
	}
	return runs, nil
}

func (r *Repository) EnqueueTenderParticipants(ctx context.Context, trdBuyIDs []int64) error {
	const op = "syncpipeline.Repository.EnqueueTenderParticipants"

	if len(trdBuyIDs) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for _, id := range trdBuyIDs {
		if id <= 0 {
			continue
		}
		batch.Queue(`
			INSERT INTO tender_participant_sync_queue (trd_buy_id, status)
			VALUES ($1, $2)
			ON CONFLICT (trd_buy_id) DO UPDATE
			SET status = CASE
					WHEN tender_participant_sync_queue.status IN ($3, $4)
						THEN tender_participant_sync_queue.status
					ELSE $2
				END,
				updated_at = NOW()
		`, id, StatusPending, StatusCompleted, StatusRunning)
	}

	results := r.pool.SendBatch(ctx, batch)
	defer results.Close()
	for range batch.Len() {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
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

	rows, err := r.pool.Query(ctx, `
		WITH picked AS (
			SELECT trd_buy_id
			FROM tender_participant_sync_queue
			WHERE status = $1
				OR (status = $2 AND (leased_until IS NULL OR leased_until < NOW()))
				OR (status = $3 AND leased_until < NOW())
			ORDER BY trd_buy_id
			LIMIT $4
			FOR UPDATE SKIP LOCKED
		)
		UPDATE tender_participant_sync_queue q
		SET status = $3,
			attempts = q.attempts + 1,
			lease_owner = $5,
			leased_until = NOW() + make_interval(secs => $6::int),
			updated_at = NOW()
		FROM picked
		WHERE q.trd_buy_id = picked.trd_buy_id
		RETURNING q.trd_buy_id, q.attempts
	`, StatusPending, StatusError, StatusRunning, limit, workerID, int(lease.Seconds()))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	jobs := make([]TenderJob, 0, limit)
	for rows.Next() {
		var job TenderJob
		if err = rows.Scan(&job.TrdBuyID, &job.Attempts); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}
		jobs = append(jobs, job)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows: %w", op, err)
	}
	return jobs, nil
}

func (r *Repository) CompleteTenderJob(ctx context.Context, trdBuyID int64) error {
	const op = "syncpipeline.Repository.CompleteTenderJob"

	_, err := r.pool.Exec(ctx, `
		UPDATE tender_participant_sync_queue
		SET status = $2,
			lease_owner = NULL,
			leased_until = NULL,
			completed_at = NOW(),
			updated_at = NOW()
		WHERE trd_buy_id = $1
	`, trdBuyID, StatusCompleted)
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

	_, err := r.pool.Exec(ctx, `
		UPDATE tender_participant_sync_queue
		SET status = $2,
			lease_owner = NULL,
			leased_until = NOW() + interval '10 minutes',
			last_error = $3,
			updated_at = NOW()
		WHERE trd_buy_id = $1
	`, trdBuyID, StatusError, runErr.Error())
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
