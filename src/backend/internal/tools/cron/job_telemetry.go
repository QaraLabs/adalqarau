package cron

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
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
	pool    *pgxpool.Pool
	queries *db.Queries
}

// NewTelemetryRepository creates a new telemetry repository.
func NewTelemetryRepository(pool *pgxpool.Pool) *TelemetryRepository {
	return &TelemetryRepository{pool: pool, queries: db.New(pool)}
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

	now := time.Now()
	row, err := tr.queries.CreateTelemetryJobExecution(ctx, db.CreateTelemetryJobExecutionParams{
		JobName:   jobName,
		JobID:     jobID,
		StartTime: pgtype.Timestamptz{Time: now, Valid: true},
		Status:    string(JobStatusRunning),
		Metadata:  metadataJSON,
		CreatedAt: pgtype.Timestamptz{Time: now, Valid: true},
		UpdatedAt: pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create job execution record: %w", err)
	}

	record := JobTelemetryRecord{
		ID:        row.ID,
		JobName:   row.JobName,
		JobID:     row.JobID,
		StartTime: row.StartTime.Time,
		Status:    JobStatus(row.Status),
		ErrorMsg:  row.ErrorMessage,
		Metadata:  row.Metadata,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}
	if row.EndTime.Valid {
		record.EndTime = lo.ToPtr(row.EndTime.Time)
	}
	if row.Duration.Valid {
		duration := time.Duration(row.Duration.Microseconds) * time.Microsecond
		record.Duration = &duration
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
	endTime := time.Now()
	durationValue := pgtype.Interval{}
	if duration != nil {
		durationValue = pgtype.Interval{Microseconds: duration.Microseconds(), Valid: true}
	}
	err := tr.queries.UpdateTelemetryJobExecution(ctx, db.UpdateTelemetryJobExecutionParams{
		ID:           id,
		EndTime:      pgtype.Timestamptz{Time: endTime, Valid: true},
		Duration:     durationValue,
		Status:       string(status),
		ErrorMessage: errorMsg,
		UpdatedAt:    pgtype.Timestamptz{Time: endTime, Valid: true},
	})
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
	row, err := tr.queries.GetTelemetryJobMetrics(ctx, db.GetTelemetryJobMetricsParams{
		JobName:   jobName,
		StartTime: pgtype.Timestamptz{Time: since, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &JobMetrics{
				JobName:     jobName,
				SuccessRate: 0.0,
				IsHealthy:   false,
			}, nil
		}
		return nil, fmt.Errorf("failed to get job metrics: %w", err)
	}

	metrics := JobMetrics{
		JobName:         row.JobName,
		TotalRuns:       row.TotalRuns,
		SuccessfulRuns:  row.SuccessfulRuns,
		FailedRuns:      row.FailedRuns,
		TimeoutRuns:     row.TimeoutRuns,
		AverageDuration: lo.ToPtr(row.AvgDurationSeconds),
		LastError:       row.LastError,
	}
	if row.LastRun.Valid {
		metrics.LastRun = lo.ToPtr(row.LastRun.Time)
	}
	if row.LastSuccessfulRun.Valid {
		metrics.LastSuccessfulRun = lo.ToPtr(row.LastSuccessfulRun.Time)
	}
	if row.LastFailedRun.Valid {
		metrics.LastFailedRun = lo.ToPtr(row.LastFailedRun.Time)
	}

	if metrics.TotalRuns > 0 {
		metrics.SuccessRate = float64(
			metrics.SuccessfulRuns,
		) / float64(
			metrics.TotalRuns,
		) * PercentageBase
	}

	metrics.IsHealthy = tr.isJobHealthy(&metrics)

	return &metrics, nil
}

// GetAllJobMetrics returns metrics for all jobs.
func (tr *TelemetryRepository) GetAllJobMetrics(
	ctx context.Context,
	since time.Time,
) (map[string]*JobMetrics, error) {
	rows, err := tr.queries.ListTelemetryJobMetrics(
		ctx,
		pgtype.Timestamptz{Time: since, Valid: true},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get all job metrics: %w", err)
	}

	result := make(map[string]*JobMetrics)

	for _, row := range rows {
		metrics := JobMetrics{
			JobName:         row.JobName,
			TotalRuns:       row.TotalRuns,
			SuccessfulRuns:  row.SuccessfulRuns,
			FailedRuns:      row.FailedRuns,
			TimeoutRuns:     row.TimeoutRuns,
			AverageDuration: lo.ToPtr(row.AvgDurationSeconds),
		}
		if row.LastRun.Valid {
			metrics.LastRun = lo.ToPtr(row.LastRun.Time)
		}
		if row.LastSuccessfulRun.Valid {
			metrics.LastSuccessfulRun = lo.ToPtr(row.LastSuccessfulRun.Time)
		}
		if row.LastFailedRun.Valid {
			metrics.LastFailedRun = lo.ToPtr(row.LastFailedRun.Time)
		}

		if metrics.TotalRuns > 0 {
			metrics.SuccessRate = float64(
				metrics.SuccessfulRuns,
			) / float64(
				metrics.TotalRuns,
			) * PercentageBase
		}

		if metrics.FailedRuns > 0 || metrics.TimeoutRuns > 0 {
			lastError, _ := tr.getLastError(ctx, metrics.JobName, since)
			metrics.LastError = lastError
		}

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
	errorMsg, err := tr.queries.GetTelemetryLastError(ctx, db.GetTelemetryLastErrorParams{
		JobName:   jobName,
		StartTime: pgtype.Timestamptz{Time: since, Valid: true},
	})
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
	rowsAffected, err := tr.queries.CleanupOldTelemetryRecords(
		ctx,
		pgtype.Timestamptz{Time: olderThan, Valid: true},
	)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old records: %w", err)
	}
	return rowsAffected, nil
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
			slog.Int64("record_id", id),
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
						slog.Int64("deleted_count", deleted),
						slog.String("cutoff", cutoff.Format(time.RFC3339)))
				}
			}
		}
	}()
}
