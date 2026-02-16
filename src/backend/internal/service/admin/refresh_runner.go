package admin

import (
	"context"
	"errors"
	"fmt"
	"time"

	adminrepo "github.com/DACA-Project/daca/src/backend/internal/repository/admin"
	"github.com/DACA-Project/daca/src/backend/internal/tools/cron"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
	"github.com/google/uuid"
)

var ErrRefreshAlreadyRunning = errors.New("refresh is already running")

// RefreshProcessor executes refresh logic for a target.
type RefreshProcessor func(ctx context.Context) error

// RefreshJobConfig binds target with telemetry job and processor.
type RefreshJobConfig struct {
	Target    RefreshTarget
	JobName   string
	Timeout   time.Duration
	Processor RefreshProcessor
}

type refreshRepository interface {
	HasRunningJob(ctx context.Context, jobName string) (bool, error)
}

// DefaultRefreshRunner runs manual refreshes with telemetry tracking.
type DefaultRefreshRunner struct {
	repo      refreshRepository
	telemetry *cron.JobTelemetryManager
	jobs      map[RefreshTarget]RefreshJobConfig
}

func NewDefaultRefreshRunner(
	repo refreshRepository,
	telemetry *cron.JobTelemetryManager,
	jobConfigs []RefreshJobConfig,
) *DefaultRefreshRunner {
	jobs := make(map[RefreshTarget]RefreshJobConfig, len(jobConfigs))
	for _, cfg := range jobConfigs {
		jobs[cfg.Target] = cfg
	}

	return &DefaultRefreshRunner{
		repo:      repo,
		telemetry: telemetry,
		jobs:      jobs,
	}
}

// TriggerRefresh starts target refresh asynchronously.
func (r *DefaultRefreshRunner) TriggerRefresh(ctx context.Context, target RefreshTarget) error {
	jobCfg, ok := r.jobs[target]
	if !ok {
		return adminrepo.ErrUnsupportedRefreshTarget
	}

	isRunning, err := r.repo.HasRunningJob(ctx, jobCfg.JobName)
	if err != nil {
		return fmt.Errorf("check running refresh: %w", err)
	}
	if isRunning {
		return ErrRefreshAlreadyRunning
	}

	record, err := r.telemetry.StartJobExecution(
		ctx,
		jobCfg.JobName,
		uuid.NewString(),
		map[string]any{
			"source": "admin_manual",
			"target": string(target),
		},
	)
	if err != nil {
		return fmt.Errorf("start refresh telemetry: %w", err)
	}

	go r.executeJob(jobCfg, record.ID)

	return nil
}

func (r *DefaultRefreshRunner) executeJob(jobCfg RefreshJobConfig, recordID int64) {
	ctx := context.Background()
	start := time.Now()

	runCtx, cancel := context.WithTimeout(ctx, jobCfg.Timeout)
	defer cancel()

	err := jobCfg.Processor(runCtx)
	status := cron.JobStatusCompleted
	if err != nil {
		status = cron.JobStatusFailed
	}

	duration := time.Since(start)
	if completeErr := r.telemetry.CompleteJobExecution(ctx, recordID, status, &duration, err); completeErr != nil {
		logger.Error(ctx, "Failed to complete manual refresh telemetry",
			logger.WithString("job_name", jobCfg.JobName),
			logger.WithInt64("record_id", recordID),
			logger.WithError(completeErr))
	}
}
