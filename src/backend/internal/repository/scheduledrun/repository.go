// Package scheduledrun persists the durable record of job occurrences.
//
// River executes the work. A scheduled run is the product-facing record of one
// occurrence: when it was due, how it ended, and which pipeline it belongs to.
package scheduledrun

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	uniqueViolation       = "23505"
	oneRunningPerJobIndex = "scheduled_runs_one_running_per_job_key"
)

const (
	StatusCompleted = "completed"
	StatusFailed    = "failed"
	StatusSkipped   = "skipped"
	StatusPartial   = "partial"
)

// Run identifies a scheduled run bound to the River job working it.
type Run struct {
	ID            int64
	RiverJobID    int64
	JobName       string
	ScheduledAt   time.Time
	Attempts      int
	MaxAttempts   int
	AnalysisRunID int64
}

// Dispatchable is a pending run that still needs a River job.
type Dispatchable struct {
	ID          int64
	JobName     string
	Attempts    int
	MaxAttempts int
}

// Orphan is a run whose worker stopped without finishing it.
type Orphan struct {
	ID            int64
	JobName       string
	Status        string
	RiverJobID    int64
	AnalysisRunID int64
}

// BoundRun is a pending run waiting for a River retry.
type BoundRun struct {
	ID         int64
	JobName    string
	RiverJobID int64
}

// AnalysisStep declares one step of a nightly analysis run.
type AnalysisStep struct {
	JobName     string
	MaxAttempts int
	DependsOn   []string
}

// AnalysisRun is a finished nightly analysis run.
type AnalysisRun struct {
	ID          int64
	Status      string
	ScheduledAt time.Time
	CreatedAt   time.Time
	FinishedAt  time.Time
}

// AnalysisStepResult reports how one step of an analysis run ended.
type AnalysisStepResult struct {
	JobName    string
	Status     string
	StartedAt  *time.Time
	FinishedAt *time.Time
	LastError  string
}

// InputState captures what the analysis steps read.
type InputState struct {
	Generation int64
	ConfigHash string
}

type Repository struct {
	queries Queries
}

type Queries interface {
	BindScheduledRunToRiverJob(context.Context, db.BindScheduledRunToRiverJobParams) error
	BumpIngestionGeneration(context.Context) error
	ClaimDispatchableScheduledRuns(context.Context, int32) ([]db.ClaimDispatchableScheduledRunsRow, error)
	CreateAnalysisRun(context.Context, pgtype.Timestamptz) (int64, error)
	DeferScheduledRun(context.Context, db.DeferScheduledRunParams) (int64, error)
	DeleteMissingCronJobs(context.Context, []string) error
	EnqueueAnalysisStep(context.Context, db.EnqueueAnalysisStepParams) error
	EnqueueScheduledRun(context.Context, db.EnqueueScheduledRunParams) error
	FinishAnalysisRunIfDone(context.Context, int64) (db.FinishAnalysisRunIfDoneRow, error)
	FinishScheduledRun(context.Context, db.FinishScheduledRunParams) (int64, error)
	GetAnalysisInputState(context.Context) (db.GetAnalysisInputStateRow, error)
	GetCronJob(context.Context, string) (db.CronJob, error)
	GetLastCompletedScheduledRunID(context.Context, []string) (int64, error)
	GetLastScheduledRunFingerprint(context.Context, string) (string, error)
	GetOverdueAnalysisRun(context.Context, int32) (db.GetOverdueAnalysisRunRow, error)
	HeartbeatScheduledRun(context.Context, db.HeartbeatScheduledRunParams) (int64, error)
	ListAnalysisRunSteps(context.Context, int64) ([]db.ListAnalysisRunStepsRow, error)
	ListOpenAnalysisRunIDs(context.Context) ([]int64, error)
	ListStalePendingBoundScheduledRuns(context.Context, db.ListStalePendingBoundScheduledRunsParams) ([]db.ListStalePendingBoundScheduledRunsRow, error)
	RecordMissedCronRun(context.Context, db.RecordMissedCronRunParams) error
	RecoverOrphanedScheduledRuns(context.Context, int32) ([]db.RecoverOrphanedScheduledRunsRow, error)
	RetryScheduledRunLater(context.Context, db.RetryScheduledRunLaterParams) (int64, error)
	StartScheduledRun(context.Context, db.StartScheduledRunParams) (db.StartScheduledRunRow, error)
	UnbindScheduledRun(context.Context, db.UnbindScheduledRunParams) (int64, error)
	UpdateCronJobsNextRun(context.Context, db.UpdateCronJobsNextRunParams) (int64, error)
	UpsertCronJob(context.Context, db.UpsertCronJobParams) error
	UpsertOperationalProcessHeartbeat(context.Context, db.UpsertOperationalProcessHeartbeatParams) error
}

func New(queries Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) DeleteMissingJobs(ctx context.Context, jobNames []string) error {
	if err := r.queries.DeleteMissingCronJobs(ctx, jobNames); err != nil {
		return fmt.Errorf("delete missing cron jobs: %w", err)
	}
	return nil
}

func (r *Repository) Enqueue(
	ctx context.Context,
	jobName string,
	scheduledAt time.Time,
	maxAttempts int,
) error {
	err := r.queries.EnqueueScheduledRun(ctx, db.EnqueueScheduledRunParams{
		JobName:     jobName,
		ScheduledAt: timestamptz(scheduledAt),
		MaxAttempts: int32(max(maxAttempts, 1)),
	})
	if err != nil {
		return fmt.Errorf("enqueue scheduled run: %w", err)
	}
	return nil
}

// ReconcileJob stores the job definition and settles an occurrence that came
// due while no scheduler was running. An occurrence missed by less than catchUp
// is enqueued; an older one is recorded as failed so the gap stays visible.
func (r *Repository) ReconcileJob(
	ctx context.Context,
	jobName string,
	schedule string,
	maxAttempts int,
	nextRunAt time.Time,
	now time.Time,
	catchUp time.Duration,
) error {
	maxAttempts = max(maxAttempts, 1)
	current, err := r.queries.GetCronJob(ctx, jobName)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("get cron job: %w", err)
	}
	if err == nil && current.Enabled && current.NextRunAt.Valid &&
		!current.NextRunAt.Time.After(now) {
		missedAt := current.NextRunAt.Time
		if now.Sub(missedAt) <= catchUp {
			if err = r.Enqueue(ctx, jobName, missedAt, maxAttempts); err != nil {
				return err
			}
		} else if err = r.queries.RecordMissedCronRun(ctx, db.RecordMissedCronRunParams{
			JobName:     jobName,
			ScheduledAt: timestamptz(missedAt),
			MaxAttempts: int32(maxAttempts),
		}); err != nil {
			return fmt.Errorf("record missed cron run: %w", err)
		}
	}
	return r.StoreJob(ctx, jobName, schedule, maxAttempts, nextRunAt)
}

// StoreJob stores an enabled job definition and its next occurrence without
// settling missed ones. Pipeline steps use it: their occurrences belong to the
// pipeline start, which is reconciled on its own.
func (r *Repository) StoreJob(
	ctx context.Context,
	jobName string,
	schedule string,
	maxAttempts int,
	nextRunAt time.Time,
) error {
	if err := r.queries.UpsertCronJob(ctx, db.UpsertCronJobParams{
		JobName:     jobName,
		Schedule:    &schedule,
		Enabled:     true,
		MaxAttempts: int32(max(maxAttempts, 1)),
		NextRunAt:   timestamptz(nextRunAt),
	}); err != nil {
		return fmt.Errorf("upsert cron job: %w", err)
	}
	return nil
}

// DisableJob stores a job that neither fires nor accepts manual runs.
func (r *Repository) DisableJob(ctx context.Context, jobName string, maxAttempts int) error {
	if err := r.queries.UpsertCronJob(ctx, db.UpsertCronJobParams{
		JobName:     jobName,
		Enabled:     false,
		MaxAttempts: int32(max(maxAttempts, 1)),
	}); err != nil {
		return fmt.Errorf("upsert cron job: %w", err)
	}
	return nil
}

func (r *Repository) SetNextRun(ctx context.Context, jobNames []string, nextRunAt time.Time) error {
	if _, err := r.queries.UpdateCronJobsNextRun(ctx, db.UpdateCronJobsNextRunParams{
		NextRunAt: timestamptz(nextRunAt),
		JobNames:  jobNames,
	}); err != nil {
		return fmt.Errorf("update cron job next run: %w", err)
	}
	return nil
}

func (r *Repository) Heartbeat(ctx context.Context, processName, instanceID string) error {
	err := r.queries.UpsertOperationalProcessHeartbeat(
		ctx,
		db.UpsertOperationalProcessHeartbeatParams{
			ProcessName: processName,
			InstanceID:  instanceID,
		},
	)
	if err != nil {
		return fmt.Errorf("record process heartbeat: %w", err)
	}
	return nil
}

// ClaimDispatchable locks pending runs that are ready for a River job. Call it
// on transaction-scoped queries; the locks are what keep two dispatchers from
// binding the same run twice.
func (r *Repository) ClaimDispatchable(ctx context.Context, limit int) ([]Dispatchable, error) {
	rows, err := r.queries.ClaimDispatchableScheduledRuns(ctx, int32(limit))
	if err != nil {
		return nil, fmt.Errorf("claim dispatchable scheduled runs: %w", err)
	}
	result := make([]Dispatchable, 0, len(rows))
	for _, row := range rows {
		result = append(result, Dispatchable{
			ID:          row.ID,
			JobName:     row.JobName,
			Attempts:    int(row.Attempts),
			MaxAttempts: int(row.MaxAttempts),
		})
	}
	return result, nil
}

func (r *Repository) Bind(ctx context.Context, id, riverJobID int64) error {
	if err := r.queries.BindScheduledRunToRiverJob(ctx, db.BindScheduledRunToRiverJobParams{
		RiverJobID: riverJobID,
		ID:         id,
	}); err != nil {
		return fmt.Errorf("bind scheduled run to River job: %w", err)
	}
	return nil
}

// ErrJobBusy reports that another occurrence of the same job is running.
var ErrJobBusy = errors.New("another occurrence of the job is running")

// ErrRunNotBound reports that the run was finished or handed to another River
// job, so the caller no longer owns it.
var ErrRunNotBound = errors.New("run is no longer bound to this job")

// Start marks the run as running for the given River job. It reports false
// when the run is already terminal or bound to another job, in which case the
// caller has nothing to do, and ErrJobBusy when the job is already running.
func (r *Repository) Start(ctx context.Context, id, riverJobID int64, workerID string) (Run, bool, error) {
	row, err := r.queries.StartScheduledRun(ctx, db.StartScheduledRunParams{
		WorkerID:   &workerID,
		ID:         id,
		RiverJobID: riverJobID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Run{}, false, nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation &&
		pgErr.ConstraintName == oneRunningPerJobIndex {
		return Run{}, false, ErrJobBusy
	}
	if err != nil {
		return Run{}, false, fmt.Errorf("start scheduled run: %w", err)
	}
	return Run{
		ID:            row.ID,
		RiverJobID:    riverJobID,
		JobName:       row.JobName,
		ScheduledAt:   row.ScheduledAt.Time,
		Attempts:      int(row.Attempts),
		MaxAttempts:   int(row.MaxAttempts),
		AnalysisRunID: row.AnalysisRunID,
	}, true, nil
}

func (r *Repository) ExtendHeartbeat(ctx context.Context, run Run) error {
	rows, err := r.queries.HeartbeatScheduledRun(ctx, db.HeartbeatScheduledRunParams{
		ID:         run.ID,
		RiverJobID: run.RiverJobID,
	})
	return requireBound("heartbeat scheduled run", rows, err)
}

// Finish records a terminal status: completed, skipped, or failed.
func (r *Repository) Finish(ctx context.Context, run Run, status, errorText, fingerprint string) error {
	params := db.FinishScheduledRunParams{
		Status:     status,
		LastError:  errorText,
		ID:         run.ID,
		RiverJobID: run.RiverJobID,
	}
	if fingerprint != "" {
		params.InputFingerprint = &fingerprint
	}
	rows, err := r.queries.FinishScheduledRun(ctx, params)
	return requireBound("finish scheduled run", rows, err)
}

// RetryLater records a failed attempt that River will retry at availableAt.
func (r *Repository) RetryLater(ctx context.Context, run Run, runErr error, availableAt time.Time) error {
	rows, err := r.queries.RetryScheduledRunLater(ctx, db.RetryScheduledRunLaterParams{
		AvailableAt: timestamptz(availableAt),
		LastError:   errorMessage(runErr),
		ID:          run.ID,
		RiverJobID:  run.RiverJobID,
	})
	return requireBound("retry scheduled run later", rows, err)
}

// Defer returns the run to pending without spending an attempt.
func (r *Repository) Defer(ctx context.Context, run Run, delay time.Duration) error {
	rows, err := r.queries.DeferScheduledRun(ctx, db.DeferScheduledRunParams{
		DelaySeconds: int32(delay.Seconds()),
		ID:           run.ID,
		RiverJobID:   run.RiverJobID,
	})
	return requireBound("defer scheduled run", rows, err)
}

func (r *Repository) RecoverOrphans(ctx context.Context, staleAfter time.Duration) ([]Orphan, error) {
	rows, err := r.queries.RecoverOrphanedScheduledRuns(ctx, int32(staleAfter.Seconds()))
	if err != nil {
		return nil, fmt.Errorf("recover orphaned scheduled runs: %w", err)
	}
	result := make([]Orphan, 0, len(rows))
	for _, row := range rows {
		result = append(result, Orphan{
			ID:            row.ID,
			JobName:       row.JobName,
			Status:        row.Status,
			RiverJobID:    row.RiverJobID,
			AnalysisRunID: row.AnalysisRunID,
		})
	}
	return result, nil
}

func (r *Repository) ListStaleBound(ctx context.Context, staleAfter time.Duration, limit int) ([]BoundRun, error) {
	rows, err := r.queries.ListStalePendingBoundScheduledRuns(ctx, db.ListStalePendingBoundScheduledRunsParams{
		StaleSeconds: int32(staleAfter.Seconds()),
		LimitCount:   int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list stale bound scheduled runs: %w", err)
	}
	result := make([]BoundRun, 0, len(rows))
	for _, row := range rows {
		result = append(result, BoundRun{ID: row.ID, JobName: row.JobName, RiverJobID: row.RiverJobID})
	}
	return result, nil
}

func (r *Repository) Unbind(ctx context.Context, run BoundRun) error {
	if _, err := r.queries.UnbindScheduledRun(ctx, db.UnbindScheduledRunParams{
		ID:         run.ID,
		RiverJobID: run.RiverJobID,
	}); err != nil {
		return fmt.Errorf("unbind scheduled run: %w", err)
	}
	return nil
}

// LastFingerprint returns the input fingerprint of the job's latest completed
// or skipped run, or an empty string when there is none.
func (r *Repository) LastFingerprint(ctx context.Context, jobName string) (string, error) {
	fingerprint, err := r.queries.GetLastScheduledRunFingerprint(ctx, jobName)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get last scheduled run fingerprint: %w", err)
	}
	return fingerprint, nil
}

// LastCompletedRunID returns the newest run of any of the jobs that actually
// recomputed its result, or zero.
func (r *Repository) LastCompletedRunID(ctx context.Context, jobNames []string) (int64, error) {
	if len(jobNames) == 0 {
		return 0, nil
	}
	id, err := r.queries.GetLastCompletedScheduledRunID(ctx, jobNames)
	if err != nil {
		return 0, fmt.Errorf("get last completed scheduled run: %w", err)
	}
	return id, nil
}

func (r *Repository) InputState(ctx context.Context) (InputState, error) {
	row, err := r.queries.GetAnalysisInputState(ctx)
	if err != nil {
		return InputState{}, fmt.Errorf("get analysis input state: %w", err)
	}
	return InputState{Generation: row.Generation, ConfigHash: row.ConfigHash}, nil
}

// BumpIngestionGeneration marks that ingested data is about to change. Call it
// before the write commits so a concurrent analysis step never records a
// fingerprint that hides the change.
func (r *Repository) BumpIngestionGeneration(ctx context.Context) error {
	if err := r.queries.BumpIngestionGeneration(ctx); err != nil {
		return fmt.Errorf("bump ingestion generation: %w", err)
	}
	return nil
}

// StartAnalysisRun creates the run and its steps. It reports false when a run
// for the occurrence already exists. Call it on transaction-scoped queries.
func (r *Repository) StartAnalysisRun(
	ctx context.Context,
	scheduledAt time.Time,
	steps []AnalysisStep,
) (bool, error) {
	runID, err := r.queries.CreateAnalysisRun(ctx, timestamptz(scheduledAt))
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("create analysis run: %w", err)
	}
	for _, step := range steps {
		dependsOn := step.DependsOn
		if dependsOn == nil {
			dependsOn = []string{}
		}
		if err = r.queries.EnqueueAnalysisStep(ctx, db.EnqueueAnalysisStepParams{
			JobName:       step.JobName,
			ScheduledAt:   timestamptz(scheduledAt),
			MaxAttempts:   int32(max(step.MaxAttempts, 1)),
			AnalysisRunID: runID,
			DependsOn:     dependsOn,
		}); err != nil {
			return false, fmt.Errorf("enqueue analysis step %s: %w", step.JobName, err)
		}
	}
	return true, nil
}

// FinishAnalysisRunIfDone closes the run once every step is terminal. It
// reports false while steps are still pending or running.
func (r *Repository) FinishAnalysisRunIfDone(ctx context.Context, id int64) (AnalysisRun, bool, error) {
	row, err := r.queries.FinishAnalysisRunIfDone(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return AnalysisRun{}, false, nil
	}
	if err != nil {
		return AnalysisRun{}, false, fmt.Errorf("finish analysis run: %w", err)
	}
	return AnalysisRun{
		ID:          row.ID,
		Status:      row.Status,
		ScheduledAt: row.ScheduledAt.Time,
		CreatedAt:   row.CreatedAt.Time,
		FinishedAt:  row.FinishedAt.Time,
	}, true, nil
}

// OpenAnalysisRunIDs returns the analysis runs not yet closed.
func (r *Repository) OpenAnalysisRunIDs(ctx context.Context) ([]int64, error) {
	ids, err := r.queries.ListOpenAnalysisRunIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list open analysis runs: %w", err)
	}
	return ids, nil
}

func (r *Repository) AnalysisRunSteps(ctx context.Context, id int64) ([]AnalysisStepResult, error) {
	rows, err := r.queries.ListAnalysisRunSteps(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list analysis run steps: %w", err)
	}
	result := make([]AnalysisStepResult, 0, len(rows))
	for _, row := range rows {
		step := AnalysisStepResult{JobName: row.JobName, Status: row.Status, LastError: row.LastError}
		if row.StartedAt.Valid {
			step.StartedAt = &row.StartedAt.Time
		}
		if row.FinishedAt.Valid {
			step.FinishedAt = &row.FinishedAt.Time
		}
		result = append(result, step)
	}
	return result, nil
}

// OverdueAnalysisRun returns the oldest run still open after the deadline.
func (r *Repository) OverdueAnalysisRun(ctx context.Context, deadline time.Duration) (AnalysisRun, bool, error) {
	row, err := r.queries.GetOverdueAnalysisRun(ctx, int32(deadline.Seconds()))
	if errors.Is(err, pgx.ErrNoRows) {
		return AnalysisRun{}, false, nil
	}
	if err != nil {
		return AnalysisRun{}, false, fmt.Errorf("get overdue analysis run: %w", err)
	}
	return AnalysisRun{ID: row.ID, ScheduledAt: row.ScheduledAt.Time, CreatedAt: row.CreatedAt.Time}, true, nil
}

func requireBound(operation string, rowsAffected int64, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", operation, err)
	}
	if rowsAffected != 1 {
		return fmt.Errorf("%s: %w", operation, ErrRunNotBound)
	}
	return nil
}

func errorMessage(err error) string {
	if err == nil {
		return "unknown scheduled run error"
	}
	return err.Error()
}

func timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}
