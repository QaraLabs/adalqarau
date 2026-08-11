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
	DeferScheduledRun(context.Context, db.DeferScheduledRunParams) (int64, error)
	FinishScheduledRun(context.Context, db.FinishScheduledRunParams) (int64, error)
	GetOperationalProcessHeartbeat(context.Context, string) (pgtype.Timestamptz, error)
	PermanentlyFailScheduledRun(context.Context, db.PermanentlyFailScheduledRunParams) (int64, error)
	UpsertOperationalProcessHeartbeat(context.Context, db.UpsertOperationalProcessHeartbeatParams) error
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

func (r *Repository) LastHeartbeat(
	ctx context.Context,
	processName string,
) (time.Time, bool, error) {
	heartbeat, err := r.queries.GetOperationalProcessHeartbeat(ctx, processName)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("get process heartbeat: %w", err)
	}
	return heartbeat.Time, true, nil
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
