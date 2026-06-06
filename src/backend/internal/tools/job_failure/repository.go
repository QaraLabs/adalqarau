package job_failure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
)

// ErrNotFound is returned when a job failure record is not found.
var ErrNotFound = errors.New("job failure record not found")

// JobFailureRecord represents a persisted job failure record.
type JobFailureRecord struct {
	ID             int64      `db:"id"`
	JobName        string     `db:"job_name"`
	JobID          string     `db:"job_id"`
	ErrorMessage   string     `db:"error_message"`
	FailureCount   int        `db:"failure_count"`
	FirstFailureAt time.Time  `db:"first_failure_at"`
	LastFailureAt  time.Time  `db:"last_failure_at"`
	DeadLettered   bool       `db:"dead_lettered"`
	DeadLetteredAt *time.Time `db:"dead_lettered_at"`
	ResetAt        *time.Time `db:"reset_at"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"`
}

// Repository handles persistence of job failure data.
type Repository struct {
	queries *db.Queries
}

// NewRepository creates a new failure repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{queries: db.New(pool)}
}

// RecordFailure records or updates a job failure in the database.
func (r *Repository) RecordFailure(
	ctx context.Context,
	jobName, jobID, errorMsg string,
) (*JobFailureRecord, error) {
	const op = "job_failure.Repository.RecordFailure"

	now := time.Now()

	row, err := r.queries.RecordJobFailure(ctx, db.RecordJobFailureParams{
		JobName:        jobName,
		JobID:          jobID,
		ErrorMessage:   errorMsg,
		FirstFailureAt: pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("%s: failed to record job failure: %w", op, err)
	}

	record := &JobFailureRecord{
		ID:             row.ID,
		JobName:        row.JobName,
		JobID:          row.JobID,
		ErrorMessage:   row.ErrorMessage,
		FailureCount:   int(row.FailureCount),
		FirstFailureAt: row.FirstFailureAt.Time,
		LastFailureAt:  row.LastFailureAt.Time,
		DeadLettered:   row.DeadLettered,
		CreatedAt:      row.CreatedAt.Time,
		UpdatedAt:      row.UpdatedAt.Time,
	}
	if row.DeadLetteredAt.Valid {
		record.DeadLetteredAt = lo.ToPtr(row.DeadLetteredAt.Time)
	}
	if row.ResetAt.Valid {
		record.ResetAt = lo.ToPtr(row.ResetAt.Time)
	}

	return record, nil
}

// MarkDeadLettered marks a job as dead-lettered.
func (r *Repository) MarkDeadLettered(ctx context.Context, jobName string) error {
	const op = "job_failure.Repository.MarkDeadLettered"

	now := time.Now()
	err := r.queries.MarkJobDeadLettered(ctx, db.MarkJobDeadLetteredParams{
		JobName:        jobName,
		DeadLetteredAt: pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("%s: failed to mark job as dead-lettered: %w", op, err)
	}

	return nil
}

// GetFailureRecord retrieves a failure record for a job.
func (r *Repository) GetFailureRecord(
	ctx context.Context,
	jobName string,
) (*JobFailureRecord, error) {
	const op = "job_failure.Repository.GetFailureRecord"

	row, err := r.queries.GetJobFailureRecord(ctx, jobName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, ErrNotFound)
		}
		return nil, fmt.Errorf("%s: failed to get failure record: %w", op, err)
	}

	record := &JobFailureRecord{
		ID:             row.ID,
		JobName:        row.JobName,
		JobID:          row.JobID,
		ErrorMessage:   row.ErrorMessage,
		FailureCount:   int(row.FailureCount),
		FirstFailureAt: row.FirstFailureAt.Time,
		LastFailureAt:  row.LastFailureAt.Time,
		DeadLettered:   row.DeadLettered,
		CreatedAt:      row.CreatedAt.Time,
		UpdatedAt:      row.UpdatedAt.Time,
	}
	if row.DeadLetteredAt.Valid {
		record.DeadLetteredAt = lo.ToPtr(row.DeadLetteredAt.Time)
	}
	if row.ResetAt.Valid {
		record.ResetAt = lo.ToPtr(row.ResetAt.Time)
	}

	return record, nil
}

// IsDeadLettered checks if a job is dead-lettered.
func (r *Repository) IsDeadLettered(ctx context.Context, jobName string) (bool, error) {
	const op = "job_failure.Repository.IsDeadLettered"

	deadLettered, err := r.queries.IsJobDeadLettered(ctx, jobName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("%s: failed to check dead-lettered status: %w", op, err)
	}

	return deadLettered, nil
}

// ResetJob resets the failure tracking for a job.
func (r *Repository) ResetJob(ctx context.Context, jobName string) error {
	const op = "job_failure.Repository.ResetJob"

	now := time.Now()
	err := r.queries.ResetJobFailure(ctx, db.ResetJobFailureParams{
		JobName: jobName,
		ResetAt: pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("%s: failed to reset job: %w", op, err)
	}

	return nil
}

// GetAllDeadLettered returns all dead-lettered jobs.
func (r *Repository) GetAllDeadLettered(ctx context.Context) ([]*JobFailureRecord, error) {
	const op = "job_failure.Repository.GetAllDeadLettered"

	rows, err := r.queries.ListDeadLetteredJobs(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get dead-lettered jobs: %w", op, err)
	}

	return lo.Map(rows, func(row db.JobFailure, _ int) *JobFailureRecord {
		record := &JobFailureRecord{
			ID:             row.ID,
			JobName:        row.JobName,
			JobID:          row.JobID,
			ErrorMessage:   row.ErrorMessage,
			FailureCount:   int(row.FailureCount),
			FirstFailureAt: row.FirstFailureAt.Time,
			LastFailureAt:  row.LastFailureAt.Time,
			DeadLettered:   row.DeadLettered,
			CreatedAt:      row.CreatedAt.Time,
			UpdatedAt:      row.UpdatedAt.Time,
		}
		if row.DeadLetteredAt.Valid {
			record.DeadLetteredAt = lo.ToPtr(row.DeadLetteredAt.Time)
		}
		if row.ResetAt.Valid {
			record.ResetAt = lo.ToPtr(row.ResetAt.Time)
		}
		return record
	}), nil
}

// GetAllFailures returns all job failure records.
func (r *Repository) GetAllFailures(ctx context.Context) ([]*JobFailureRecord, error) {
	const op = "job_failure.Repository.GetAllFailures"

	rows, err := r.queries.ListJobFailures(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get failure records: %w", op, err)
	}

	return lo.Map(rows, func(row db.JobFailure, _ int) *JobFailureRecord {
		record := &JobFailureRecord{
			ID:             row.ID,
			JobName:        row.JobName,
			JobID:          row.JobID,
			ErrorMessage:   row.ErrorMessage,
			FailureCount:   int(row.FailureCount),
			FirstFailureAt: row.FirstFailureAt.Time,
			LastFailureAt:  row.LastFailureAt.Time,
			DeadLettered:   row.DeadLettered,
			CreatedAt:      row.CreatedAt.Time,
			UpdatedAt:      row.UpdatedAt.Time,
		}
		if row.DeadLetteredAt.Valid {
			record.DeadLetteredAt = lo.ToPtr(row.DeadLetteredAt.Time)
		}
		if row.ResetAt.Valid {
			record.ResetAt = lo.ToPtr(row.ResetAt.Time)
		}
		return record
	}), nil
}

// LoadState loads all failure state from database.
func (r *Repository) LoadState(ctx context.Context) (map[string]*JobFailureRecord, error) {
	const op = "job_failure.Repository.LoadState"

	records, err := r.GetAllFailures(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	state := make(map[string]*JobFailureRecord)
	for _, record := range records {
		state[record.JobName] = record
	}

	return state, nil
}

// CleanupOldRecords removes old failure records that were reset.
func (r *Repository) CleanupOldRecords(ctx context.Context, olderThan time.Time) (int64, error) {
	const op = "job_failure.Repository.CleanupOldRecords"

	rowsAffected, err := r.queries.CleanupOldJobFailureRecords(
		ctx,
		pgtype.Timestamptz{Time: olderThan, Valid: true},
	)
	if err != nil {
		return 0, fmt.Errorf("%s: failed to cleanup old records: %w", op, err)
	}
	return rowsAffected, nil
}

// AddError stores multiple errors as JSON array.
type ErrorList []string

// MarshalJSON implements json.Marshaler.
func (e ErrorList) MarshalJSON() ([]byte, error) {
	const op = "job_failure.ErrorList.MarshalJSON"

	data, err := json.Marshal([]string(e))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return data, nil
}

// UnmarshalJSON implements json.Unmarshaler.
func (e *ErrorList) UnmarshalJSON(data []byte) error {
	const op = "job_failure.ErrorList.UnmarshalJSON"

	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	*e = list
	return nil
}
