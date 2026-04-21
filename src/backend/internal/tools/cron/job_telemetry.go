package cron

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Constants for telemetry calculations and thresholds.
const (
	// PercentageBase is used for percentage calculations (success rate).
	PercentageBase = 100
	// MinSuccessRateThreshold defines the minimum success rate for healthy jobs.
	MinSuccessRateThreshold = 80.0
	// MetricsCacheExpiry is the default cache expiry for metrics.
	MetricsCacheExpiry = 5 * time.Minute
	// MetricsCleanupInterval is the interval for cleanup operations.
	MetricsCleanupInterval = 24 * time.Hour
)

// JobTelemetryRecord represents a persisted job execution record.
type JobTelemetryRecord struct {
	ID        int64           `json:"id"                      db:"id"`
	JobName   string          `json:"job_name"                db:"job_name"`
	JobID     string          `json:"job_id"                  db:"job_id"`
	StartTime time.Time       `json:"start_time"              db:"start_time"`
	EndTime   *time.Time      `json:"end_time,omitempty"      db:"end_time"`
	Duration  *time.Duration  `json:"duration,omitempty"      db:"duration"`
	Status    JobStatus       `json:"status"                  db:"status"`
	ErrorMsg  *string         `json:"error_message,omitempty" db:"error_message"`
	Metadata  json.RawMessage `json:"metadata,omitempty"      db:"metadata"`
	CreatedAt time.Time       `json:"created_at"              db:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"              db:"updated_at"`
}

// JobMetrics represents aggregated metrics for a job.
type JobMetrics struct {
	JobName           string     `json:"job_name"`
	LastRun           *time.Time `json:"last_run,omitempty"`
	LastSuccessfulRun *time.Time `json:"last_successful_run,omitempty"`
	LastFailedRun     *time.Time `json:"last_failed_run,omitempty"`
	TotalRuns         int64      `json:"total_runs"`
	SuccessfulRuns    int64      `json:"successful_runs"`
	FailedRuns        int64      `json:"failed_runs"`
	TimeoutRuns       int64      `json:"timeout_runs"`
	AverageDuration   *float64   `json:"average_duration_seconds,omitempty"`
	SuccessRate       float64    `json:"success_rate"`
	IsHealthy         bool       `json:"is_healthy"`
	LastError         *string    `json:"last_error,omitempty"`
}

// TelemetryRepository handles persistence of job telemetry data.
type TelemetryRepository struct {
	pool *pgxpool.Pool
}

// NewTelemetryRepository creates a new telemetry repository.
func NewTelemetryRepository(pool *pgxpool.Pool) *TelemetryRepository {
	return &TelemetryRepository{pool: pool}
}

// CreateJobExecution creates a new job execution record.
func (tr *TelemetryRepository) CreateJobExecution(
	ctx context.Context,
	jobName, jobID string,
	metadata map[string]interface{},
) (*JobTelemetryRecord, error) {
	var metadataJSON json.RawMessage
	if metadata != nil {
		data, err := json.Marshal(metadata)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal metadata: %w", err)
		}
		metadataJSON = data
	}

	query := `
		INSERT INTO job_telemetry (job_name, job_id, start_time, status, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, job_name, job_id, start_time, end_time, duration, status, error_message, metadata, created_at, updated_at
	`

	now := time.Now()
	var record JobTelemetryRecord

	err := tr.pool.QueryRow(ctx, query,
		jobName, jobID, now, JobStatusRunning, metadataJSON, now, now,
	).Scan(
		&record.ID, &record.JobName, &record.JobID, &record.StartTime, &record.EndTime,
		&record.Duration, &record.Status, &record.ErrorMsg, &record.Metadata,
		&record.CreatedAt, &record.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create job execution record: %w", err)
	}

	return &record, nil
}

// UpdateJobExecution updates a job execution record with completion details.
func (tr *TelemetryRepository) UpdateJobExecution(
	ctx context.Context,
	id int64,
	status JobStatus,
	duration *time.Duration,
	errorMsg *string,
) error {
	query := `
		UPDATE job_telemetry
		SET end_time = $2, duration = $3, status = $4, error_message = $5, updated_at = $6
		WHERE id = $1
	`

	endTime := time.Now()
	_, err := tr.pool.Exec(ctx, query, id, endTime, duration, status, errorMsg, endTime)
	if err != nil {
		return fmt.Errorf("failed to update job execution record: %w", err)
	}

	return nil
}

// GetJobMetrics calculates metrics for a specific job.
func (tr *TelemetryRepository) GetJobMetrics(
	ctx context.Context,
	jobName string,
	since time.Time,
) (*JobMetrics, error) {
	query := `
		SELECT
			job_name,
			MAX(start_time) as last_run,
			MAX(CASE WHEN status = 'completed' THEN start_time END) as last_successful_run,
			MAX(CASE WHEN status IN ('failed', 'timeout') THEN start_time END) as last_failed_run,
			COUNT(*) as total_runs,
			COUNT(CASE WHEN status = 'completed' THEN 1 END) as successful_runs,
			COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed_runs,
			COUNT(CASE WHEN status = 'timeout' THEN 1 END) as timeout_runs,
			AVG(EXTRACT(EPOCH FROM duration)) as avg_duration_seconds,
			(SELECT error_message FROM job_telemetry
			 WHERE job_name = $1 AND status IN ('failed', 'timeout') AND start_time >= $2
			 ORDER BY start_time DESC LIMIT 1) as last_error
		FROM job_telemetry
		WHERE job_name = $1 AND start_time >= $2
		GROUP BY job_name
	`

	var metrics JobMetrics
	var avgDuration *float64

	err := tr.pool.QueryRow(ctx, query, jobName, since).Scan(
		&metrics.JobName,
		&metrics.LastRun,
		&metrics.LastSuccessfulRun,
		&metrics.LastFailedRun,
		&metrics.TotalRuns,
		&metrics.SuccessfulRuns,
		&metrics.FailedRuns,
		&metrics.TimeoutRuns,
		&avgDuration,
		&metrics.LastError,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// No records found, return empty metrics
			return &JobMetrics{
				JobName:     jobName,
				SuccessRate: 0.0,
				IsHealthy:   false,
			}, nil
		}
		return nil, fmt.Errorf("failed to get job metrics: %w", err)
	}

	metrics.AverageDuration = avgDuration

	// Calculate success rate
	if metrics.TotalRuns > 0 {
		metrics.SuccessRate = float64(
			metrics.SuccessfulRuns,
		) / float64(
			metrics.TotalRuns,
		) * PercentageBase
	}

	// Determine health status
	metrics.IsHealthy = tr.isJobHealthy(&metrics)

	return &metrics, nil
}

// GetAllJobMetrics returns metrics for all jobs.
func (tr *TelemetryRepository) GetAllJobMetrics(
	ctx context.Context,
	since time.Time,
) (map[string]*JobMetrics, error) {
	query := `
		SELECT
			job_name,
			MAX(start_time) as last_run,
			MAX(CASE WHEN status = 'completed' THEN start_time END) as last_successful_run,
			MAX(CASE WHEN status IN ('failed', 'timeout') THEN start_time END) as last_failed_run,
			COUNT(*) as total_runs,
			COUNT(CASE WHEN status = 'completed' THEN 1 END) as successful_runs,
			COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed_runs,
			COUNT(CASE WHEN status = 'timeout' THEN 1 END) as timeout_runs,
			AVG(EXTRACT(EPOCH FROM duration)) as avg_duration_seconds
		FROM job_telemetry
		WHERE start_time >= $1
		GROUP BY job_name
		ORDER BY job_name
	`

	rows, err := tr.pool.Query(ctx, query, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get all job metrics: %w", err)
	}
	defer rows.Close()

	result := make(map[string]*JobMetrics)

	for rows.Next() {
		var metrics JobMetrics
		var avgDuration *float64

		err = rows.Scan(
			&metrics.JobName,
			&metrics.LastRun,
			&metrics.LastSuccessfulRun,
			&metrics.LastFailedRun,
			&metrics.TotalRuns,
			&metrics.SuccessfulRuns,
			&metrics.FailedRuns,
			&metrics.TimeoutRuns,
			&avgDuration,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job metrics: %w", err)
		}

		metrics.AverageDuration = avgDuration

		// Calculate success rate
		if metrics.TotalRuns > 0 {
			metrics.SuccessRate = float64(
				metrics.SuccessfulRuns,
			) / float64(
				metrics.TotalRuns,
			) * PercentageBase
		}

		// Get last error for failed jobs
		if metrics.FailedRuns > 0 || metrics.TimeoutRuns > 0 {
			lastError, _ := tr.getLastError(ctx, metrics.JobName, since)
			metrics.LastError = lastError
		}

		// Determine health status
		metrics.IsHealthy = tr.isJobHealthy(&metrics)

		result[metrics.JobName] = &metrics
	}

	return result, nil
}

// getLastError retrieves the last error message for a job.
func (tr *TelemetryRepository) getLastError(
	ctx context.Context,
	jobName string,
	since time.Time,
) (*string, error) {
	query := `
		SELECT error_message
		FROM job_telemetry
		WHERE job_name = $1 AND status IN ('failed', 'timeout') AND start_time >= $2
		ORDER BY start_time DESC
		LIMIT 1
	`

	var errorMsg *string
	err := tr.pool.QueryRow(ctx, query, jobName, since).Scan(&errorMsg)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	return errorMsg, nil
}

// isJobHealthy determines if a job is considered healthy.
func (tr *TelemetryRepository) isJobHealthy(metrics *JobMetrics) bool {
	// Job is unhealthy if:
	// 1. Success rate is below 80%
	// 2. Last run was more than 24 hours ago (for regular jobs)
	// 3. More than 3 consecutive failures

	if metrics.SuccessRate < MinSuccessRateThreshold {
		return false
	}

	if metrics.LastRun != nil {
		if time.Since(*metrics.LastRun) > 24*time.Hour {
			return false
		}
	}

	return true
}

// CleanupOldRecords removes old telemetry records.
func (tr *TelemetryRepository) CleanupOldRecords(
	ctx context.Context,
	olderThan time.Time,
) (int64, error) {
	query := `DELETE FROM job_telemetry WHERE created_at < $1`
	result, err := tr.pool.Exec(ctx, query, olderThan)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old records: %w", err)
	}
	return result.RowsAffected(), nil
}

// JobTelemetryManager manages job telemetry collection and persistence.
type JobTelemetryManager struct {
	repository      *TelemetryRepository
	cache           map[string]*JobMetrics
	cacheMu         sync.RWMutex
	cacheExpiry     time.Duration
	lastCacheUpdate time.Time
}

// NewJobTelemetryManager creates a new telemetry manager.
func NewJobTelemetryManager(pool *pgxpool.Pool) *JobTelemetryManager {
	return &JobTelemetryManager{
		repository:  NewTelemetryRepository(pool),
		cache:       make(map[string]*JobMetrics),
		cacheExpiry: MetricsCacheExpiry, // Cache for 5 minutes
	}
}

// StartJobExecution starts tracking a job execution.
func (jtm *JobTelemetryManager) StartJobExecution(
	ctx context.Context,
	jobName, jobID string,
	metadata map[string]interface{},
) (*JobTelemetryRecord, error) {
	return jtm.repository.CreateJobExecution(ctx, jobName, jobID, metadata)
}

// CompleteJobExecution completes a job execution with results.
func (jtm *JobTelemetryManager) CompleteJobExecution(
	ctx context.Context,
	id int64,
	status JobStatus,
	duration *time.Duration,
	err error,
) error {
	var errorMsg *string
	if err != nil {
		msg := err.Error()
		errorMsg = &msg
	}

	updateErr := jtm.repository.UpdateJobExecution(ctx, id, status, duration, errorMsg)
	if updateErr != nil {
		logger.Error(ctx, "Failed to update job execution record",
			logger.WithInt64("record_id", id),
			logger.WithError(updateErr))
		return updateErr
	}

	// Invalidate cache to force refresh
	jtm.cacheMu.Lock()
	jtm.lastCacheUpdate = time.Time{}
	jtm.cacheMu.Unlock()

	return nil
}

// GetJobMetrics returns metrics for a specific job with caching.
func (jtm *JobTelemetryManager) GetJobMetrics(
	ctx context.Context,
	jobName string,
) (*JobMetrics, error) {
	// Check cache first
	jtm.cacheMu.RLock()
	if time.Since(jtm.lastCacheUpdate) < jtm.cacheExpiry {
		if metrics, exists := jtm.cache[jobName]; exists {
			jtm.cacheMu.RUnlock()
			return metrics, nil
		}
	}
	jtm.cacheMu.RUnlock()

	// Fetch from repository
	since := time.Now().Add(-7 * 24 * time.Hour) // Last 7 days
	metrics, err := jtm.repository.GetJobMetrics(ctx, jobName, since)
	if err != nil {
		return nil, err
	}

	// Update cache
	jtm.cacheMu.Lock()
	jtm.cache[jobName] = metrics
	jtm.cacheMu.Unlock()

	return metrics, nil
}

// GetAllJobMetrics returns metrics for all jobs with caching.
func (jtm *JobTelemetryManager) GetAllJobMetrics(
	ctx context.Context,
) (map[string]*JobMetrics, error) {
	// Check cache
	jtm.cacheMu.RLock()
	if time.Since(jtm.lastCacheUpdate) < jtm.cacheExpiry && len(jtm.cache) > 0 {
		result := make(map[string]*JobMetrics)
		for k, v := range jtm.cache {
			result[k] = v
		}
		jtm.cacheMu.RUnlock()
		return result, nil
	}
	jtm.cacheMu.RUnlock()

	// Fetch from repository
	since := time.Now().Add(-7 * 24 * time.Hour) // Last 7 days
	metrics, err := jtm.repository.GetAllJobMetrics(ctx, since)
	if err != nil {
		return nil, err
	}

	// Update cache
	jtm.cacheMu.Lock()
	jtm.cache = metrics
	jtm.lastCacheUpdate = time.Now()
	jtm.cacheMu.Unlock()

	return metrics, nil
}

// GetHealthStatus returns overall job health status.
func (jtm *JobTelemetryManager) GetHealthStatus(
	ctx context.Context,
) (bool, map[string]interface{}, error) {
	metrics, err := jtm.GetAllJobMetrics(ctx)
	if err != nil {
		return false, nil, err
	}

	healthyJobs := 0
	totalJobs := len(metrics)
	unhealthyJobs := make([]string, 0)

	for jobName, jobMetrics := range metrics {
		if jobMetrics.IsHealthy {
			healthyJobs++
		} else {
			unhealthyJobs = append(unhealthyJobs, jobName)
		}
	}

	overallHealthy := len(unhealthyJobs) == 0

	details := map[string]interface{}{
		"total_jobs":      totalJobs,
		"healthy_jobs":    healthyJobs,
		"unhealthy_jobs":  unhealthyJobs,
		"overall_healthy": overallHealthy,
		"metrics":         metrics,
	}

	return overallHealthy, details, nil
}

// StartCleanupJob starts a background job to clean up old telemetry records.
func (jtm *JobTelemetryManager) StartCleanupJob(
	ctx context.Context,
	retentionPeriod time.Duration,
) {
	go func() {
		ticker := time.NewTicker(MetricsCleanupInterval) // Run daily
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cutoff := time.Now().Add(-retentionPeriod)
				deleted, err := jtm.repository.CleanupOldRecords(ctx, cutoff)
				if err != nil {
					logger.Error(ctx, "Failed to cleanup old telemetry records",
						logger.WithError(err))
				} else if deleted > 0 {
					logger.Info(ctx, "Cleaned up old telemetry records",
						logger.WithInt64("deleted_count", deleted),
						logger.WithString("cutoff", cutoff.Format(time.RFC3339)))
				}
			}
		}
	}()
}
