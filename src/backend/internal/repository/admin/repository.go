package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/filters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }

func repositoryPagination(limit int32, offset int64) (int32, error) {
	if limit < filters.MinLimit {
		limit = filters.DefaultLimit
	} else if limit > filters.MaxLimit {
		limit = filters.MaxLimit
	}
	if offset < 0 || offset > math.MaxInt32 {
		return 0, fmt.Errorf("pagination offset outside supported range: %d", offset)
	}
	return limit, nil
}

func publicationObjectID(bucket, key string) string {
	hash := sha256.Sum256([]byte(bucket + "\x00" + key))
	return hex.EncodeToString(hash[:16])
}

func (r *Repository) GetCompanyReports(ctx context.Context, filter adminmodel.CompanyReportsFilter) ([]adminmodel.CompanyReport, int64, error) {
	limit, err := repositoryPagination(filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.GetCompanyReports: %w", err)
	}
	params := db.GetAdminCompanyReportsParams{Bin: lo.EmptyableToPtr(filter.Bin), IsDeleted: filter.IsDeleted, LimitCount: limit, OffsetCount: filter.Offset}
	rows, err := r.queries.GetAdminCompanyReports(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.GetCompanyReports: list: %w", err)
	}
	total, err := r.queries.CountAdminCompanyReports(ctx, db.CountAdminCompanyReportsParams{Bin: params.Bin, IsDeleted: params.IsDeleted})
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.GetCompanyReports: count: %w", err)
	}
	result := make([]adminmodel.CompanyReport, len(rows))
	for i, row := range rows {
		result[i] = adminmodel.CompanyReport{ID: row.ID, Bin: row.Bin, ReportDate: row.ReportDate.Time, RegionsScope: row.RegionsScope, IndicatorsScope: row.IndicatorsScope, Bucket: row.Bucket, ObjectKey: row.ObjectKey, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time, IsDeleted: row.IsDeleted}
	}
	return result, total, nil
}
func (r *Repository) GetCompanyReportByID(ctx context.Context, id int64) (adminmodel.CompanyReport, error) {
	row, err := r.queries.GetCompanyReportByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return adminmodel.CompanyReport{}, adminmodel.ErrNotFound
	}
	if err != nil {
		return adminmodel.CompanyReport{}, fmt.Errorf("admin.Repository.GetCompanyReportByID: %w", err)
	}
	return adminmodel.CompanyReport{ID: row.ID, Bin: row.Bin, ReportDate: row.ReportDate.Time, RegionsScope: row.RegionsScope, IndicatorsScope: row.IndicatorsScope, Bucket: row.Bucket, ObjectKey: row.ObjectKey, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time, IsDeleted: row.IsDeleted}, nil
}
func (r *Repository) DeleteCompanyReportByID(ctx context.Context, id int64, defaultBucket string) error {
	_, err := r.queries.DeleteAdminCompanyReportByID(ctx, db.DeleteAdminCompanyReportByIDParams{ID: id, DefaultBucket: defaultBucket})
	if errors.Is(err, pgx.ErrNoRows) {
		return adminmodel.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("admin.Repository.DeleteCompanyReportByID: %w", err)
	}
	return nil
}

func (r *Repository) GetUnloads(ctx context.Context, filter adminmodel.UnloadsFilter) ([]adminmodel.Unload, int64, error) {
	limit, err := repositoryPagination(filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.GetUnloads: %w", err)
	}
	author := lo.EmptyableToPtr(filter.Author)
	rows, err := r.queries.GetAdminUnloads(ctx, db.GetAdminUnloadsParams{Author: author, LimitCount: limit, OffsetCount: filter.Offset})
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.GetUnloads: list: %w", err)
	}
	total, err := r.queries.CountAdminUnloads(ctx, author)
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.GetUnloads: count: %w", err)
	}
	result := make([]adminmodel.Unload, len(rows))
	for i, row := range rows {
		u := adminmodel.Unload{ID: int64(row.ID), Author: row.Author, Status: row.Status, Indicator: row.Indicator, URL: row.Url, CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time, PublicationReconciliationFailed: row.PublicationReconciliationFailed != nil && *row.PublicationReconciliationFailed, PublicationAttempts: row.PublicationCleanupAttempts}
		if row.OutputBucket != nil {
			u.OutputBucket = *row.OutputBucket
		}
		if row.OutputKey != nil {
			u.OutputKey = *row.OutputKey
		}
		if row.PublicationBucket != nil && row.PublicationKey != nil {
			u.PublicationObjectID = publicationObjectID(*row.PublicationBucket, *row.PublicationKey)
		}
		u.PublicationNextRetryAt = sqlcutil.TimestamptzPtr(row.PublicationCleanupRetryNotBefore)
		result[i] = u
	}
	return result, total, nil
}
func (r *Repository) GetUnloadByID(ctx context.Context, id int64) (adminmodel.Unload, error) {
	row, err := r.queries.GetAdminUnloadByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return adminmodel.Unload{}, adminmodel.ErrNotFound
	}
	if err != nil {
		return adminmodel.Unload{}, fmt.Errorf("admin.Repository.GetUnloadByID: %w", err)
	}
	unload := adminmodel.Unload{ID: row.ID, URL: row.Url}
	if row.OutputBucket != nil {
		unload.OutputBucket = *row.OutputBucket
	}
	if row.OutputKey != nil {
		unload.OutputKey = *row.OutputKey
	}
	return unload, nil
}
func (r *Repository) DeleteUnloadByID(ctx context.Context, id int64, defaultBucket string) error {
	_, err := r.queries.DeleteAdminUnloadByID(ctx, db.DeleteAdminUnloadByIDParams{ID: id, DefaultBucket: defaultBucket})
	if errors.Is(err, pgx.ErrNoRows) {
		return adminmodel.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("admin.Repository.DeleteUnloadByID: %w", err)
	}
	return nil
}
func (r *Repository) DeleteAllExportsAndQueue(ctx context.Context, defaultBucket string) error {
	if _, err := r.queries.DeleteAllExportsAndQueue(ctx, defaultBucket); err != nil {
		return fmt.Errorf("admin.Repository.DeleteAllExportsAndQueue: %w", err)
	}
	return nil
}
func (r *Repository) ListQueuedExportObjects(ctx context.Context, batchSize int32) ([]adminmodel.StorageObject, error) {
	rows, err := r.queries.ListQueuedExportObjects(ctx, batchSize)
	if err != nil {
		return nil, fmt.Errorf("admin.Repository.ListQueuedExportObjects: %w", err)
	}
	objects := make([]adminmodel.StorageObject, len(rows))
	for i, row := range rows {
		objects[i] = adminmodel.StorageObject{ID: row.ID, Bucket: row.Bucket, Key: row.ObjectKey}
	}
	return objects, nil
}
func (r *Repository) ClearQueuedExportObject(ctx context.Context, id int64) error {
	if _, err := r.queries.ClearQueuedExportObject(ctx, id); err != nil {
		return fmt.Errorf("admin.Repository.ClearQueuedExportObject: %w", err)
	}
	return nil
}

func (r *Repository) ListIndicatorAccessFlags(ctx context.Context) ([]adminmodel.IndicatorAccessFlag, error) {
	rows, e := r.queries.ListIndicatorAccessFlags(ctx)
	if e != nil {
		return nil, fmt.Errorf("admin.Repository.ListIndicatorAccessFlags: %w", e)
	}
	v := make([]adminmodel.IndicatorAccessFlag, len(rows))
	for i, row := range rows {
		v[i] = accessFlag(row)
	}
	return v, nil
}
func (r *Repository) UpdateIndicatorAccessFlag(ctx context.Context, flag adminmodel.IndicatorAccessFlag, description string) (adminmodel.IndicatorAccessFlag, error) {
	row, e := r.queries.UpdateIndicatorAccessFlag(ctx, db.UpdateIndicatorAccessFlagParams{Enabled: flag.Enabled, AllowedRoleIds: flag.AllowedRoleIDs, Description: description, Indicator: string(flag.Indicator)})
	if e != nil {
		return adminmodel.IndicatorAccessFlag{}, fmt.Errorf("admin.Repository.UpdateIndicatorAccessFlag: %w", e)
	}
	return accessFlag(row), nil
}
func accessFlag(row db.IndicatorAccessFlag) adminmodel.IndicatorAccessFlag {
	return adminmodel.IndicatorAccessFlag{Indicator: adminmodel.Indicator(row.Indicator), Enabled: row.Enabled, AllowedRoleIDs: row.AllowedRoleIds, UpdatedAt: sqlcutil.TimestamptzPtr(row.UpdatedAt)}
}

func (r *Repository) ListSyncRuns(ctx context.Context, filter adminmodel.SyncRunsFilter) ([]adminmodel.SyncRun, int64, error) {
	limit, err := repositoryPagination(filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.ListSyncRuns: %w", err)
	}
	rows, e := r.queries.ListAdminContractSyncRuns(ctx, db.ListAdminContractSyncRunsParams{PendingStatus: "pending", RunningStatus: "running", CompletedStatus: "completed", ErrorStatus: "error", Status: lo.EmptyableToPtr(filter.Status), LimitCount: limit, OffsetCount: filter.Offset})
	if e != nil {
		return nil, 0, fmt.Errorf("admin.Repository.ListSyncRuns: list: %w", e)
	}
	total, e := r.queries.CountAdminContractSyncRuns(ctx, lo.EmptyableToPtr(filter.Status))
	if e != nil {
		return nil, 0, fmt.Errorf("admin.Repository.ListSyncRuns: count: %w", e)
	}
	v := make([]adminmodel.SyncRun, len(rows))
	for i, row := range rows {
		v[i] = adminmodel.SyncRun{ID: row.ID, Mode: row.Mode, SyncFrom: row.SyncFrom.Time, SyncTo: row.SyncTo.Time, Status: row.Status, ErrorMessage: lo.FromPtr(row.ErrorMessage), CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time, CompletedAt: sqlcutil.TimestamptzPtr(row.CompletedAt), TotalTasks: row.TotalTasks, PendingTasks: row.PendingTasks, RunningTasks: row.RunningTasks, CompletedTasks: row.CompletedTasks, ErrorTasks: row.ErrorTasks}
	}
	return v, total, nil
}
func (r *Repository) ListSyncTasks(ctx context.Context, filter adminmodel.SyncTasksFilter) ([]adminmodel.SyncTask, int64, error) {
	limit, err := repositoryPagination(filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.ListSyncTasks: %w", err)
	}
	params := db.ListAdminContractSyncTasksParams{RunID: filter.RunID, Status: lo.EmptyableToPtr(filter.Status), LimitCount: limit, OffsetCount: filter.Offset}
	rows, e := r.queries.ListAdminContractSyncTasks(ctx, params)
	if e != nil {
		return nil, 0, fmt.Errorf("admin.Repository.ListSyncTasks: list: %w", e)
	}
	total, e := r.queries.CountAdminContractSyncTasks(ctx, db.CountAdminContractSyncTasksParams{RunID: filter.RunID, Status: params.Status})
	if e != nil {
		return nil, 0, fmt.Errorf("admin.Repository.ListSyncTasks: count: %w", e)
	}
	v := make([]adminmodel.SyncTask, len(rows))
	for i, row := range rows {
		v[i] = adminmodel.SyncTask{ID: row.ID, RunID: row.RunID, SyncFrom: row.SyncFrom.Time, SyncTo: row.SyncTo.Time, CursorAfter: row.CursorAfter, Status: row.Status, Attempts: row.Attempts, LeaseOwner: lo.FromPtr(row.LeaseOwner), LeasedUntil: sqlcutil.TimestamptzPtr(row.LeasedUntil), ContractsSynced: row.ContractsSynced, LastError: lo.FromPtr(row.LastError), CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time, CompletedAt: sqlcutil.TimestamptzPtr(row.CompletedAt)}
	}
	return v, total, nil
}
func (r *Repository) RetryDeadLetterSyncTasks(ctx context.Context, ids []int64) (int64, error) {
	v, e := r.queries.RetryAdminDeadLetterContractSyncTasks(ctx, db.RetryAdminDeadLetterContractSyncTasksParams{PendingStatus: "pending", TaskIds: ids, ErrorStatus: "error", RunningStatus: "running"})
	if e != nil {
		return 0, fmt.Errorf("admin.Repository.RetryDeadLetterSyncTasks: %w", e)
	}
	return v, nil
}
func (r *Repository) IsSyncPipelinePaused(ctx context.Context) (bool, error) {
	config, err := r.queries.GetServiceConfigByKey(ctx, serviceconfig.KeyContractSyncPipelineEnabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return !serviceconfig.DefaultContractSyncPipelineEnabled, nil
	}
	if err != nil {
		return false, fmt.Errorf("admin.Repository.IsSyncPipelinePaused: %w", err)
	}
	enabled, err := strconv.ParseBool(config.Value)
	if err != nil {
		return false, fmt.Errorf("admin.Repository.IsSyncPipelinePaused: parse value: %w", err)
	}
	return !enabled, nil
}
func (r *Repository) SetSyncPipelinePaused(ctx context.Context, paused bool) error {
	value := "true"
	if paused {
		value = "false"
	}
	e := r.queries.UpsertServiceConfig(ctx, db.UpsertServiceConfigParams{Key: serviceconfig.KeyContractSyncPipelineEnabled, Value: value, ValueType: serviceconfig.TypeBool, Description: new("Enable durable DB-backed contract sync pipeline")})
	if e != nil {
		return fmt.Errorf("admin.Repository.SetSyncPipelinePaused: %w", e)
	}
	return nil
}

func (r *Repository) ListScheduledRuns(
	ctx context.Context,
	filter adminmodel.ScheduledRunsFilter,
) ([]adminmodel.ScheduledRun, int64, error) {
	limit, err := repositoryPagination(filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.ListScheduledRuns: %w", err)
	}
	params := db.ListAdminScheduledRunsParams{
		JobName:     lo.EmptyableToPtr(filter.JobName),
		Status:      lo.EmptyableToPtr(filter.Status),
		LimitCount:  limit,
		OffsetCount: filter.Offset,
	}
	rows, err := r.queries.ListAdminScheduledRuns(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.ListScheduledRuns: list: %w", err)
	}
	total, err := r.queries.CountAdminScheduledRuns(ctx, db.CountAdminScheduledRunsParams{
		JobName: params.JobName,
		Status:  params.Status,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("admin.Repository.ListScheduledRuns: count: %w", err)
	}
	runs := make([]adminmodel.ScheduledRun, len(rows))
	for idx, row := range rows {
		runs[idx] = scheduledRun(row)
	}
	return runs, total, nil
}

func (r *Repository) ListCronJobs(ctx context.Context) ([]adminmodel.CronJob, error) {
	rows, err := r.queries.ListAdminCronJobs(ctx)
	if err != nil {
		return nil, fmt.Errorf("admin.Repository.ListCronJobs: %w", err)
	}
	jobs := make([]adminmodel.CronJob, len(rows))
	for idx, row := range rows {
		jobs[idx] = adminmodel.CronJob{
			JobName:   row.JobName,
			Schedule:  lo.FromPtr(row.Schedule),
			Enabled:   row.Enabled,
			NextRunAt: sqlcutil.TimestamptzPtr(row.NextRunAt),
		}
		if row.LastRunID != 0 {
			jobs[idx].LastRun = &adminmodel.ScheduledRun{
				ID:          row.LastRunID,
				JobName:     row.JobName,
				Status:      row.LastRunStatus,
				ScheduledAt: row.LastRunScheduledAt.Time,
				Attempts:    row.LastRunAttempts,
				MaxAttempts: row.LastRunMaxAttempts,
				LastError:   lo.FromPtr(row.LastRunError),
				StartedAt:   sqlcutil.TimestamptzPtr(row.LastRunStartedAt),
				FinishedAt:  sqlcutil.TimestamptzPtr(row.LastRunFinishedAt),
			}
		}
	}
	return jobs, nil
}

func (r *Repository) RunCronJob(
	ctx context.Context,
	jobName string,
) (adminmodel.ScheduledRun, error) {
	row, err := r.queries.RunAdminCronJob(ctx, jobName)
	if errors.Is(err, pgx.ErrNoRows) {
		return adminmodel.ScheduledRun{}, adminmodel.ErrNotFound
	}
	if err != nil {
		return adminmodel.ScheduledRun{}, fmt.Errorf("admin.Repository.RunCronJob: %w", err)
	}
	return scheduledRun(row), nil
}

func (r *Repository) RetryScheduledRun(
	ctx context.Context,
	id int64,
) (adminmodel.ScheduledRun, error) {
	row, err := r.queries.RetryAdminScheduledRun(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return adminmodel.ScheduledRun{}, adminmodel.ErrNotFound
	}
	if err != nil {
		return adminmodel.ScheduledRun{}, fmt.Errorf(
			"admin.Repository.RetryScheduledRun: %w",
			err,
		)
	}
	return scheduledRun(row), nil
}

func (r *Repository) GetScheduledRunQueueHealth(
	ctx context.Context,
) (adminmodel.ScheduledRunQueueHealth, error) {
	row, err := r.queries.GetAdminScheduledRunQueueHealth(ctx)
	if err != nil {
		return adminmodel.ScheduledRunQueueHealth{}, fmt.Errorf(
			"admin.Repository.GetScheduledRunQueueHealth: metrics: %w",
			err,
		)
	}
	heartbeats, err := r.queries.ListOperationalProcessHeartbeats(ctx)
	if err != nil {
		return adminmodel.ScheduledRunQueueHealth{}, fmt.Errorf(
			"admin.Repository.GetScheduledRunQueueHealth: heartbeats: %w",
			err,
		)
	}
	processes := make([]adminmodel.ProcessHeartbeat, len(heartbeats))
	for idx, heartbeat := range heartbeats {
		processes[idx] = adminmodel.ProcessHeartbeat{
			ProcessName: heartbeat.ProcessName,
			InstanceID:  heartbeat.InstanceID,
			HeartbeatAt: heartbeat.HeartbeatAt.Time,
		}
	}
	health := adminmodel.ScheduledRunQueueHealth{
		PendingCount:         row.PendingCount,
		TerminalFailureCount: row.TerminalFailureCount,
		OldestPendingAt:      sqlcutil.TimestamptzPtr(row.OldestPendingAt),
		Processes:            processes,
	}
	if health.OldestPendingAt != nil {
		health.OldestPendingAgeSeconds = max(
			0,
			int64(time.Since(*health.OldestPendingAt).Seconds()),
		)
	}
	return health, nil
}

func scheduledRun(row db.ScheduledRun) adminmodel.ScheduledRun {
	return adminmodel.ScheduledRun{
		ID:             row.ID,
		JobName:        row.JobName,
		Status:         row.Status,
		ScheduledAt:    row.ScheduledAt.Time,
		AvailableAt:    row.AvailableAt.Time,
		Attempts:       row.Attempts,
		MaxAttempts:    row.MaxAttempts,
		LeaseOwner:     lo.FromPtr(row.LeaseOwner),
		LastError:      lo.FromPtr(row.LastError),
		LeaseExpiresAt: sqlcutil.TimestamptzPtr(row.LeaseExpiresAt),
		HeartbeatAt:    sqlcutil.TimestamptzPtr(row.HeartbeatAt),
		CreatedAt:      row.CreatedAt.Time,
		StartedAt:      sqlcutil.TimestamptzPtr(row.StartedAt),
		FinishedAt:     sqlcutil.TimestamptzPtr(row.FinishedAt),
	}
}
