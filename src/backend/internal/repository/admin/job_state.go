package admin

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrUnsupportedRefreshTarget = errors.New("unsupported refresh target")

// JobState contains latest execution state for a cron job.
type JobState struct {
	JobName          string
	IsRunning        bool
	RunningStartedAt *time.Time
	LastCompletedAt  *time.Time
	LastStatus       string
}

// HasRunningJob checks whether a running execution exists for job name.
func (r *Repository) HasRunningJob(ctx context.Context, jobName string) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1 FROM job_telemetry
			WHERE job_name = $1 AND status = 'running'
			  AND start_time > NOW() - INTERVAL '6 hours'
		)
	`

	var isRunning bool
	if err := r.pool.QueryRow(ctx, query, jobName).Scan(&isRunning); err != nil {
		return false, fmt.Errorf("check running job %s: %w", jobName, err)
	}

	return isRunning, nil
}

// GetJobsState returns state snapshot for provided job names.
func (r *Repository) GetJobsState(
	ctx context.Context,
	jobNames []string,
) (map[string]JobState, error) {
	if len(jobNames) == 0 {
		return map[string]JobState{}, nil
	}

	const query = `
		WITH latest AS (
			SELECT DISTINCT ON (job_name)
				job_name,
				status,
				start_time,
				end_time
			FROM job_telemetry
			WHERE job_name = ANY($1)
			ORDER BY job_name, start_time DESC
		),
		running AS (
			SELECT job_name, MAX(start_time) AS running_started_at
			FROM job_telemetry
			WHERE job_name = ANY($1) AND status = 'running'
			  AND start_time > NOW() - INTERVAL '6 hours'
			GROUP BY job_name
		),
		completed AS (
			SELECT job_name, MAX(end_time) AS last_completed_at
			FROM job_telemetry
			WHERE job_name = ANY($1) AND status = 'completed'
			GROUP BY job_name
		)
		SELECT
			l.job_name,
			l.status,
			r.running_started_at,
			c.last_completed_at
		FROM latest l
		LEFT JOIN running r ON r.job_name = l.job_name
		LEFT JOIN completed c ON c.job_name = l.job_name
	`

	rows, err := r.pool.Query(ctx, query, jobNames)
	if err != nil {
		return nil, fmt.Errorf("query jobs state: %w", err)
	}
	defer rows.Close()

	states := make(map[string]JobState, len(jobNames))
	for rows.Next() {
		var state JobState
		if scanErr := rows.Scan(
			&state.JobName,
			&state.LastStatus,
			&state.RunningStartedAt,
			&state.LastCompletedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("scan jobs state: %w", scanErr)
		}

		state.IsRunning = state.RunningStartedAt != nil
		states[state.JobName] = state
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("iterate jobs state: %w", rowsErr)
	}

	for _, jobName := range jobNames {
		if _, ok := states[jobName]; !ok {
			states[jobName] = JobState{JobName: jobName}
		}
	}

	return states, nil
}
