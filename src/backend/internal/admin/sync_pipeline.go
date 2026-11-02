package admin

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
)

type SyncRunsFilter = adminmodel.SyncRunsFilter
type SyncRun = adminmodel.SyncRun
type SyncTasksFilter = adminmodel.SyncTasksFilter
type SyncTask = adminmodel.SyncTask
type ScheduledRunsFilter = adminmodel.ScheduledRunsFilter
type ScheduledRun = adminmodel.ScheduledRun
type ScheduledRunQueueHealth = adminmodel.ScheduledRunQueueHealth
type SyncRunsResult struct {
	Runs                      []SyncRun
	TotalCount                int64
	CurrentPage, CurrentLimit int32
	Paused                    bool
}
type SyncTasksResult struct {
	Tasks                     []SyncTask
	TotalCount                int64
	CurrentPage, CurrentLimit int32
}
type ScheduledRunsResult struct {
	Runs                      []ScheduledRun
	TotalCount                int64
	CurrentPage, CurrentLimit int32
}

func (s *Service) ListSyncRuns(ctx context.Context, filter SyncRunsFilter) (SyncRunsResult, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return SyncRunsResult{}, err
	}
	pagination, err := normalizeAdminPagination(filter.Page, filter.Limit)
	if err != nil {
		return SyncRunsResult{}, err
	}
	filter.Page, filter.Limit = pagination.Page, pagination.Limit
	filter.Offset = int64(pagination.Offset)
	runs, total, err := s.repository.ListSyncRuns(ctx, filter)
	if err != nil {
		return SyncRunsResult{}, err
	}
	paused, err := s.repository.IsSyncPipelinePaused(ctx)
	if err != nil {
		return SyncRunsResult{}, fmt.Errorf("pause status: %w", err)
	}
	return SyncRunsResult{Runs: runs, TotalCount: total, CurrentPage: pagination.Page, CurrentLimit: pagination.Limit, Paused: paused}, nil
}
func (s *Service) ListSyncTasks(ctx context.Context, filter SyncTasksFilter) (SyncTasksResult, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return SyncTasksResult{}, err
	}
	pagination, err := normalizeAdminPagination(filter.Page, filter.Limit)
	if err != nil {
		return SyncTasksResult{}, err
	}
	filter.Page, filter.Limit = pagination.Page, pagination.Limit
	filter.Offset = int64(pagination.Offset)
	tasks, total, err := s.repository.ListSyncTasks(ctx, filter)
	if err != nil {
		return SyncTasksResult{}, err
	}
	return SyncTasksResult{Tasks: tasks, TotalCount: total, CurrentPage: pagination.Page, CurrentLimit: pagination.Limit}, nil
}
func (s *Service) RetryDeadLetterSyncTasks(ctx context.Context, taskIDs []int64) (int64, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return 0, err
	}
	taskIDs = positiveUniqueIDs(taskIDs)
	if len(taskIDs) == 0 {
		return 0, apperror.BadRequest(nil, apperror.ReasonNoRetryTasks)
	}
	count, err := s.repository.RetryDeadLetterSyncTasks(ctx, taskIDs)
	if err != nil {
		return 0, err
	}
	return count, nil
}
func (s *Service) SetSyncPipelinePaused(ctx context.Context, paused bool) error {
	if err := s.ensureAdmin(ctx); err != nil {
		return err
	}
	if err := s.repository.SetSyncPipelinePaused(ctx, paused); err != nil {
		return err
	}
	return nil
}

func (s *Service) ListScheduledRuns(
	ctx context.Context,
	filter ScheduledRunsFilter,
) (ScheduledRunsResult, ScheduledRunQueueHealth, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return ScheduledRunsResult{}, ScheduledRunQueueHealth{}, err
	}
	if filter.Status != "" && !validScheduledRunStatus(filter.Status) {
		return ScheduledRunsResult{}, ScheduledRunQueueHealth{}, apperror.BadRequest(
			nil,
			apperror.ReasonInvalidScheduledRunStatus,
		)
	}
	pagination, err := normalizeAdminPagination(filter.Page, filter.Limit)
	if err != nil {
		return ScheduledRunsResult{}, ScheduledRunQueueHealth{}, err
	}
	filter.Page, filter.Limit = pagination.Page, pagination.Limit
	filter.Offset = int64(pagination.Offset)
	runs, total, err := s.repository.ListScheduledRuns(ctx, filter)
	if err != nil {
		return ScheduledRunsResult{}, ScheduledRunQueueHealth{}, err
	}
	health, err := s.repository.GetScheduledRunQueueHealth(ctx)
	if err != nil {
		return ScheduledRunsResult{}, ScheduledRunQueueHealth{}, fmt.Errorf("health: %w", err)
	}
	return ScheduledRunsResult{
		Runs:         runs,
		TotalCount:   total,
		CurrentPage:  pagination.Page,
		CurrentLimit: pagination.Limit,
	}, health, nil
}

func (s *Service) RetryScheduledRun(ctx context.Context, id int64) (ScheduledRun, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return ScheduledRun{}, err
	}
	if id <= 0 {
		return ScheduledRun{}, apperror.BadRequest(nil, apperror.ReasonInvalidScheduledRunID)
	}
	run, err := s.repository.RetryScheduledRun(ctx, id)
	if errors.Is(err, adminmodel.ErrNotFound) {
		return ScheduledRun{}, apperror.NotFound(err, apperror.ReasonFailedScheduledRunNotFound)
	}
	if err != nil {
		return ScheduledRun{}, err
	}
	return run, nil
}

func (s *Service) ListCronJobs(ctx context.Context) ([]adminmodel.CronJob, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return nil, err
	}
	jobs, err := s.repository.ListCronJobs(ctx)
	if err != nil {
		return nil, err
	}
	return jobs, nil
}

func (s *Service) RunCronJob(ctx context.Context, jobName string) (ScheduledRun, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return ScheduledRun{}, err
	}
	if jobName == "" {
		return ScheduledRun{}, apperror.BadRequest(nil, apperror.ReasonCronJobRequired)
	}
	run, err := s.repository.RunCronJob(ctx, jobName)
	if errors.Is(err, adminmodel.ErrNotFound) {
		return ScheduledRun{}, apperror.NotFound(err, apperror.ReasonEnabledCronJobNotFound)
	}
	if err != nil {
		return ScheduledRun{}, err
	}
	return run, nil
}

func validScheduledRunStatus(status string) bool {
	switch status {
	case "pending", "running", "completed", "failed", "skipped":
		return true
	default:
		return false
	}
}
func normalizeAdminPagination(page, limit int32) (export.Pagination, error) {
	pagination, err := export.NormalizePagination(page, limit)
	if err != nil {
		return export.Pagination{}, apperror.BadRequest(err, apperror.ReasonInvalidPagination)
	}
	return pagination, nil
}
func positiveUniqueIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}
