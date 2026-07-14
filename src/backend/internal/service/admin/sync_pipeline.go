package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
)

const (
	syncPipelineEnabledDescription = "Enable durable DB-backed contract sync pipeline"
	syncPipelinePendingStatus      = "pending"
	syncPipelineRunningStatus      = "running"
	syncPipelineCompletedStatus    = "completed"
	syncPipelineErrorStatus        = "error"
)

type SyncRunsFilter struct {
	Status string
	Page   int32
	Limit  int32
}

type SyncRun struct {
	ID             int64
	Mode           string
	SyncFrom       time.Time
	SyncTo         time.Time
	Status         string
	ErrorMessage   string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	CompletedAt    *time.Time
	TotalTasks     int64
	PendingTasks   int64
	RunningTasks   int64
	CompletedTasks int64
	ErrorTasks     int64
}

type SyncRunsResult struct {
	Runs         []SyncRun
	TotalCount   int64
	CurrentPage  int32
	TotalPages   int32
	CurrentLimit int32
}

type SyncTasksFilter struct {
	RunID  *int64
	Status string
	Page   int32
	Limit  int32
}

type SyncTask struct {
	ID              int64
	RunID           int64
	SyncFrom        time.Time
	SyncTo          time.Time
	CursorAfter     int64
	Status          string
	Attempts        int32
	LeaseOwner      string
	LeasedUntil     *time.Time
	ContractsSynced int32
	LastError       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	CompletedAt     *time.Time
}

type SyncTasksResult struct {
	Tasks        []SyncTask
	TotalCount   int64
	CurrentPage  int32
	TotalPages   int32
	CurrentLimit int32
}

func (s *Service) ListSyncRuns(ctx context.Context, filter SyncRunsFilter) (SyncRunsResult, error) {
	const op = "admin.Service.ListSyncRuns"

	if err := s.ensureAdmin(ctx); err != nil {
		return SyncRunsResult{}, err
	}

	page, limit, offset := normalizeSyncPagination(filter.Page, filter.Limit)
	rows, err := s.queries.ListAdminContractSyncRuns(ctx, db.ListAdminContractSyncRunsParams{
		PendingStatus: syncPipelinePendingStatus, RunningStatus: syncPipelineRunningStatus,
		CompletedStatus: syncPipelineCompletedStatus, ErrorStatus: syncPipelineErrorStatus,
		Status: lo.EmptyableToPtr(filter.Status), LimitCount: limit, OffsetCount: offset,
	})
	if err != nil {
		return SyncRunsResult{}, fmt.Errorf("%s: query sync runs: %w", op, err)
	}

	total, err := s.queries.CountAdminContractSyncRuns(ctx, lo.EmptyableToPtr(filter.Status))
	if err != nil {
		return SyncRunsResult{}, fmt.Errorf("%s: count sync runs: %w", op, err)
	}

	runs := make([]SyncRun, len(rows))
	for i, row := range rows {
		runs[i] = SyncRun{
			ID:             row.ID,
			Mode:           row.Mode,
			SyncFrom:       row.SyncFrom.Time,
			SyncTo:         row.SyncTo.Time,
			Status:         row.Status,
			ErrorMessage:   lo.FromPtr(row.ErrorMessage),
			CreatedAt:      row.CreatedAt.Time,
			UpdatedAt:      row.UpdatedAt.Time,
			CompletedAt:    optionalSyncTime(row.CompletedAt),
			TotalTasks:     row.TotalTasks,
			PendingTasks:   row.PendingTasks,
			RunningTasks:   row.RunningTasks,
			CompletedTasks: row.CompletedTasks,
			ErrorTasks:     row.ErrorTasks,
		}
	}

	return SyncRunsResult{
		Runs:         runs,
		TotalCount:   total,
		CurrentPage:  page,
		TotalPages:   syncTotalPages(total, limit),
		CurrentLimit: limit,
	}, nil
}

func (s *Service) ListSyncTasks(
	ctx context.Context,
	filter SyncTasksFilter,
) (SyncTasksResult, error) {
	const op = "admin.Service.ListSyncTasks"

	if err := s.ensureAdmin(ctx); err != nil {
		return SyncTasksResult{}, err
	}

	page, limit, offset := normalizeSyncPagination(filter.Page, filter.Limit)
	rows, err := s.queries.ListAdminContractSyncTasks(ctx, db.ListAdminContractSyncTasksParams{
		RunID:       filter.RunID,
		Status:      lo.EmptyableToPtr(filter.Status),
		LimitCount:  limit,
		OffsetCount: offset,
	})
	if err != nil {
		return SyncTasksResult{}, fmt.Errorf("%s: query sync tasks: %w", op, err)
	}

	total, err := s.queries.CountAdminContractSyncTasks(
		ctx,
		db.CountAdminContractSyncTasksParams{
			RunID:  filter.RunID,
			Status: lo.EmptyableToPtr(filter.Status),
		},
	)
	if err != nil {
		return SyncTasksResult{}, fmt.Errorf("%s: count sync tasks: %w", op, err)
	}

	tasks := make([]SyncTask, len(rows))
	for i, row := range rows {
		tasks[i] = SyncTask{
			ID:              row.ID,
			RunID:           row.RunID,
			SyncFrom:        row.SyncFrom.Time,
			SyncTo:          row.SyncTo.Time,
			CursorAfter:     row.CursorAfter,
			Status:          row.Status,
			Attempts:        row.Attempts,
			LeaseOwner:      lo.FromPtr(row.LeaseOwner),
			LeasedUntil:     optionalSyncTime(row.LeasedUntil),
			ContractsSynced: row.ContractsSynced,
			LastError:       lo.FromPtr(row.LastError),
			CreatedAt:       row.CreatedAt.Time,
			UpdatedAt:       row.UpdatedAt.Time,
			CompletedAt:     optionalSyncTime(row.CompletedAt),
		}
	}

	return SyncTasksResult{
		Tasks:        tasks,
		TotalCount:   total,
		CurrentPage:  page,
		TotalPages:   syncTotalPages(total, limit),
		CurrentLimit: limit,
	}, nil
}

func (s *Service) RetryDeadLetterSyncTasks(ctx context.Context, taskIDs []int64) (int64, error) {
	const op = "admin.Service.RetryDeadLetterSyncTasks"

	if err := s.ensureAdmin(ctx); err != nil {
		return 0, err
	}

	taskIDs = positiveUniqueIDs(taskIDs)
	if len(taskIDs) == 0 {
		return 0, human_error.BadRequest(nil, "Не указаны задачи для повтора")
	}

	count, err := s.queries.RetryAdminDeadLetterContractSyncTasks(
		ctx,
		db.RetryAdminDeadLetterContractSyncTasksParams{
			PendingStatus: syncPipelinePendingStatus, TaskIds: taskIDs,
			ErrorStatus: syncPipelineErrorStatus, RunningStatus: syncPipelineRunningStatus,
		},
	)
	if err != nil {
		return 0, fmt.Errorf("%s: retry sync tasks: %w", op, err)
	}
	return count, nil
}

func (s *Service) SetSyncPipelinePaused(ctx context.Context, paused bool) error {
	const op = "admin.Service.SetSyncPipelinePaused"

	if err := s.ensureAdmin(ctx); err != nil {
		return err
	}

	value := "true"
	if paused {
		value = "false"
	}

	err := s.queries.UpsertServiceConfig(ctx, db.UpsertServiceConfigParams{
		Key:         serviceconfig.KeyContractSyncPipelineEnabled,
		Value:       value,
		ValueType:   serviceconfig.TypeBool,
		Description: lo.ToPtr(syncPipelineEnabledDescription),
	})
	if err != nil {
		return fmt.Errorf("%s: set sync pipeline paused: %w", op, err)
	}
	return nil
}

func normalizeSyncPagination(page, limit int32) (int32, int32, int32) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	return page, limit, (page - 1) * limit
}

func syncTotalPages(total int64, limit int32) int32 {
	if total <= 0 || limit <= 0 {
		return 0
	}
	return int32((total + int64(limit) - 1) / int64(limit))
}

func optionalSyncTime(value pgtype.Timestamptz) *time.Time {
	if !value.Valid || value.Time.IsZero() {
		return nil
	}
	tm := value.Time
	return &tm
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
