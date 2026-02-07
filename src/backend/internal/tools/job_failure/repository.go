package job_failure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
	pool *pgxpool.Pool
}

// NewRepository creates a new failure repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// RecordFailure records or updates a job failure in the database.
func (r *Repository) RecordFailure(
	ctx context.Context,
	jobName, jobID, errorMsg string,
) (*JobFailureRecord, error) {
	now := time.Now()

	// Upsert: insert if not exists, update if exists
	query := `
		INSERT INTO job_failures (job_name, job_id, error_message, failure_count, first_failure_at, last_failure_at, created_at, updated_at)
		VALUES ($1, $2, $3, 1, $4, $4, $4, $4)
		ON CONFLICT (job_name) DO UPDATE SET
			job_id = EXCLUDED.job_id,
			error_message = CASE
				WHEN job_failures.error_message = EXCLUDED.error_message THEN job_failures.error_message
				ELSE EXCLUDED.error_message
			END,
			failure_count = job_failures.failure_count + 1,
			last_failure_at = EXCLUDED.last_failure_at,
			updated_at = EXCLUDED.updated_at
		RETURNING id, job_name, job_id, error_message, failure_count, first_failure_at, last_failure_at, dead_lettered, dead_lettered_at, reset_at, created_at, updated_at
	`

	var record JobFailureRecord
	err := r.pool.QueryRow(ctx, query, jobName, jobID, errorMsg, now).Scan(
		&record.ID,
		&record.JobName,
		&record.JobID,
		&record.ErrorMessage,
		&record.FailureCount,
		&record.FirstFailureAt,
		&record.LastFailureAt,
		&record.DeadLettered,
		&record.DeadLetteredAt,
		&record.ResetAt,
		&record.CreatedAt,
		&record.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to record job failure: %w", err)
	}

	return &record, nil
}

// MarkDeadLettered marks a job as dead-lettered.
func (r *Repository) MarkDeadLettered(ctx context.Context, jobName string) error {
	now := time.Now()
	query := `
		UPDATE job_failures
		SET dead_lettered = true, dead_lettered_at = $2, updated_at = $2
		WHERE job_name = $1
	`

	_, err := r.pool.Exec(ctx, query, jobName, now)
	if err != nil {
		return fmt.Errorf("failed to mark job as dead-lettered: %w", err)
	}

	return nil
}

// GetFailureRecord retrieves a failure record for a job.
func (r *Repository) GetFailureRecord(
	ctx context.Context,
	jobName string,
) (*JobFailureRecord, error) {
	query := `
		SELECT id, job_name, job_id, error_message, failure_count, first_failure_at, last_failure_at, dead_lettered, dead_lettered_at, reset_at, created_at, updated_at
		FROM job_failures
		WHERE job_name = $1
	`

	var record JobFailureRecord
	err := r.pool.QueryRow(ctx, query, jobName).Scan(
		&record.ID,
		&record.JobName,
		&record.JobID,
		&record.ErrorMessage,
		&record.FailureCount,
		&record.FirstFailureAt,
		&record.LastFailureAt,
		&record.DeadLettered,
		&record.DeadLetteredAt,
		&record.ResetAt,
		&record.CreatedAt,
		&record.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get failure record: %w", err)
	}

	return &record, nil
}

// IsDeadLettered checks if a job is dead-lettered.
func (r *Repository) IsDeadLettered(ctx context.Context, jobName string) (bool, error) {
	query := `SELECT dead_lettered FROM job_failures WHERE job_name = $1`

	var deadLettered bool
	err := r.pool.QueryRow(ctx, query, jobName).Scan(&deadLettered)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check dead-lettered status: %w", err)
	}

	return deadLettered, nil
}

// ResetJob resets the failure tracking for a job.
func (r *Repository) ResetJob(ctx context.Context, jobName string) error {
	now := time.Now()
	query := `
		UPDATE job_failures
		SET failure_count = 0, dead_lettered = false, dead_lettered_at = NULL, reset_at = $2, updated_at = $2
		WHERE job_name = $1
	`

	_, err := r.pool.Exec(ctx, query, jobName, now)
	if err != nil {
		return fmt.Errorf("failed to reset job: %w", err)
	}

	return nil
}

// GetAllDeadLettered returns all dead-lettered jobs.
func (r *Repository) GetAllDeadLettered(ctx context.Context) ([]*JobFailureRecord, error) {
	query := `
		SELECT id, job_name, job_id, error_message, failure_count, first_failure_at, last_failure_at, dead_lettered, dead_lettered_at, reset_at, created_at, updated_at
		FROM job_failures
		WHERE dead_lettered = true
		ORDER BY dead_lettered_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get dead-lettered jobs: %w", err)
	}
	defer rows.Close()

	var records []*JobFailureRecord
	for rows.Next() {
		var record JobFailureRecord
		err = rows.Scan(
			&record.ID,
			&record.JobName,
			&record.JobID,
			&record.ErrorMessage,
			&record.FailureCount,
			&record.FirstFailureAt,
			&record.LastFailureAt,
			&record.DeadLettered,
			&record.DeadLetteredAt,
			&record.ResetAt,
			&record.CreatedAt,
			&record.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan dead-lettered record: %w", err)
		}
		records = append(records, &record)
	}

	return records, nil
}

// GetAllFailures returns all job failure records.
func (r *Repository) GetAllFailures(ctx context.Context) ([]*JobFailureRecord, error) {
	query := `
		SELECT id, job_name, job_id, error_message, failure_count, first_failure_at, last_failure_at, dead_lettered, dead_lettered_at, reset_at, created_at, updated_at
		FROM job_failures
		WHERE failure_count > 0
		ORDER BY last_failure_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get failure records: %w", err)
	}
	defer rows.Close()

	var records []*JobFailureRecord
	for rows.Next() {
		var record JobFailureRecord
		err = rows.Scan(
			&record.ID,
			&record.JobName,
			&record.JobID,
			&record.ErrorMessage,
			&record.FailureCount,
			&record.FirstFailureAt,
			&record.LastFailureAt,
			&record.DeadLettered,
			&record.DeadLetteredAt,
			&record.ResetAt,
			&record.CreatedAt,
			&record.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan failure record: %w", err)
		}
		records = append(records, &record)
	}

	return records, nil
}

// LoadState loads all failure state from database.
func (r *Repository) LoadState(ctx context.Context) (map[string]*JobFailureRecord, error) {
	records, err := r.GetAllFailures(ctx)
	if err != nil {
		return nil, err
	}

	state := make(map[string]*JobFailureRecord)
	for _, record := range records {
		state[record.JobName] = record
	}

	return state, nil
}

// CleanupOldRecords removes old failure records that were reset.
func (r *Repository) CleanupOldRecords(ctx context.Context, olderThan time.Time) (int64, error) {
	query := `DELETE FROM job_failures WHERE reset_at IS NOT NULL AND reset_at < $1`
	result, err := r.pool.Exec(ctx, query, olderThan)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old records: %w", err)
	}
	return result.RowsAffected(), nil
}

// AddError stores multiple errors as JSON array.
type ErrorList []string

// MarshalJSON implements json.Marshaler.
func (e ErrorList) MarshalJSON() ([]byte, error) {
	return json.Marshal([]string(e))
}

// UnmarshalJSON implements json.Unmarshaler.
func (e *ErrorList) UnmarshalJSON(data []byte) error {
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	*e = list
	return nil
}
