package scheduledrun

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Run struct {
	ID          int64
	JobName     string
	LeaseOwner  string
	Attempts    int
	MaxAttempts int
}

type Repository struct {
	queries Queries
}

type Queries interface {
	ClaimScheduledRun(context.Context, db.ClaimScheduledRunParams) (db.ClaimScheduledRunRow, error)
	EnqueueScheduledRun(context.Context, db.EnqueueScheduledRunParams) error
	ExtendScheduledRunLease(context.Context, db.ExtendScheduledRunLeaseParams) (int64, error)
	GetCronJob(context.Context, string) (db.CronJob, error)
	DeferScheduledRun(context.Context, db.DeferScheduledRunParams) (int64, error)
	DisableMissingCronJobs(context.Context, []string) error
	FinishScheduledRun(context.Context, db.FinishScheduledRunParams) (int64, error)
	PermanentlyFailScheduledRun(context.Context, db.PermanentlyFailScheduledRunParams) (int64, error)
	RecordMissedCronRun(context.Context, db.RecordMissedCronRunParams) error
	UpdateCronJobNextRun(context.Context, db.UpdateCronJobNextRunParams) (int64, error)
	UpsertCronJob(context.Context, db.UpsertCronJobParams) error
	UpsertOperationalProcessHeartbeat(context.Context, db.UpsertOperationalProcessHeartbeatParams) error
}

func (r *Repository) DisableMissingJobs(ctx context.Context, jobNames []string) error {
	if err := r.queries.DisableMissingCronJobs(ctx, jobNames); err != nil {
		return fmt.Errorf("disable missing cron jobs: %w", err)
	}
	return nil
}

func New(queries Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) Enqueue(
	ctx context.Context,
	jobName string,
	scheduledAt time.Time,
	maxAttempts int,
) error {
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	err := r.queries.EnqueueScheduledRun(ctx, db.EnqueueScheduledRunParams{
		JobName: jobName,
		ScheduledAt: pgtype.Timestamptz{
			Time:  scheduledAt.UTC(),
			Valid: true,
		},
		MaxAttempts: int32(maxAttempts),
	})
	if err != nil {
		return fmt.Errorf("enqueue scheduled run: %w", err)
	}
	return nil
}

func (r *Repository) ReconcileJob(
	ctx context.Context,
	jobName string,
	schedule *string,
	enabled bool,
	maxAttempts int,
	nextRunAt time.Time,
	now time.Time,
) error {
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	current, err := r.queries.GetCronJob(ctx, jobName)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("get cron job: %w", err)
	}
	if err == nil && current.Enabled && current.NextRunAt.Valid && !current.NextRunAt.Time.After(now) {
		if err = r.queries.RecordMissedCronRun(ctx, db.RecordMissedCronRunParams{
			JobName: jobName,
			ScheduledAt: pgtype.Timestamptz{
				Time:  current.NextRunAt.Time.UTC(),
				Valid: true,
			},
			MaxAttempts: int32(maxAttempts),
		}); err != nil {
			return fmt.Errorf("record missed cron run: %w", err)
		}
	}
	params := db.UpsertCronJobParams{
		JobName:     jobName,
		Schedule:    schedule,
		Enabled:     enabled,
		MaxAttempts: int32(maxAttempts),
	}
	if enabled {
		params.NextRunAt = pgtype.Timestamptz{Time: nextRunAt.UTC(), Valid: true}
	}
	if err = r.queries.UpsertCronJob(ctx, params); err != nil {
		return fmt.Errorf("upsert cron job: %w", err)
	}
	return nil
}

func (r *Repository) SetNextRun(ctx context.Context, jobName string, nextRunAt time.Time) error {
	rowsAffected, err := r.queries.UpdateCronJobNextRun(ctx, db.UpdateCronJobNextRunParams{
		NextRunAt: pgtype.Timestamptz{Time: nextRunAt.UTC(), Valid: true},
		JobName:   jobName,
	})
	if err != nil {
		return fmt.Errorf("update cron job next run: %w", err)
	}
	if rowsAffected != 1 {
		return errors.New("update cron job next run: job disabled or missing")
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

func (r *Repository) Claim(
	ctx context.Context,
	workerID string,
	leaseDuration time.Duration,
) (Run, bool, error) {
	row, err := r.queries.ClaimScheduledRun(ctx, db.ClaimScheduledRunParams{
		WorkerID:     &workerID,
		LeaseSeconds: int32(leaseDuration.Seconds()),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Run{}, false, nil
	}
	if err != nil {
		return Run{}, false, fmt.Errorf("claim scheduled run: %w", err)
	}
	return Run{
		ID:          row.ID,
		JobName:     row.JobName,
		LeaseOwner:  workerID,
		Attempts:    int(row.Attempts),
		MaxAttempts: int(row.MaxAttempts),
	}, true, nil
}

func (r *Repository) Complete(ctx context.Context, run Run) error {
	return r.finish(ctx, run, "completed", "", 0)
}

func (r *Repository) ExtendLease(
	ctx context.Context,
	run Run,
	leaseDuration time.Duration,
) error {
	rowsAffected, err := r.queries.ExtendScheduledRunLease(
		ctx,
		db.ExtendScheduledRunLeaseParams{
			LeaseSeconds: int32(leaseDuration.Seconds()),
			ID:           run.ID,
			LeaseOwner:   &run.LeaseOwner,
		},
	)
	if err != nil {
		return fmt.Errorf("extend scheduled run lease: %w", err)
	}
	if rowsAffected != 1 {
		return errors.New("extend scheduled run lease: lease lost")
	}
	return nil
}

func (r *Repository) Defer(
	ctx context.Context,
	run Run,
	deferDelay time.Duration,
) error {
	rowsAffected, err := r.queries.DeferScheduledRun(
		ctx,
		db.DeferScheduledRunParams{
			ID:           run.ID,
			LeaseOwner:   &run.LeaseOwner,
			DelaySeconds: int32(deferDelay.Seconds()),
		},
	)
	if err != nil {
		return fmt.Errorf("defer scheduled run lease: %w", err)
	}
	if rowsAffected != 1 {
		return errors.New("defer scheduled run: lease lost")
	}
	return nil
}

func (r *Repository) Fail(ctx context.Context, run Run, runErr error, retryDelay time.Duration) error {
	if runErr == nil {
		runErr = errors.New("unknown scheduled run error")
	}
	return r.finish(ctx, run, "failed", runErr.Error(), retryDelay)
}

func (r *Repository) FailPermanent(ctx context.Context, run Run, runErr error) error {
	if runErr == nil {
		runErr = errors.New("unknown permanent scheduled run error")
	}
	errorText := runErr.Error()
	rowsAffected, err := r.queries.PermanentlyFailScheduledRun(
		ctx,
		db.PermanentlyFailScheduledRunParams{
			LastError:  &errorText,
			ID:         run.ID,
			LeaseOwner: &run.LeaseOwner,
		},
	)
	if err != nil {
		return fmt.Errorf("permanently fail scheduled run: %w", err)
	}
	if rowsAffected != 1 {
		return errors.New("permanently fail scheduled run: lease lost")
	}
	return nil
}

func (r *Repository) finish(
	ctx context.Context,
	run Run,
	status string,
	errorText string,
	retryDelay time.Duration,
) error {
	rowsAffected, err := r.queries.FinishScheduledRun(ctx, db.FinishScheduledRunParams{
		Status:            status,
		RetryDelaySeconds: int32(retryDelay.Seconds()),
		LastError:         errorText,
		ID:                run.ID,
		LeaseOwner:        &run.LeaseOwner,
	})
	if err != nil {
		return fmt.Errorf("finish scheduled run: %w", err)
	}
	if rowsAffected != 1 {
		return errors.New("finish scheduled run: lease lost")
	}
	return nil
}
