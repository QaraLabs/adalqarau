package admin

import (
	"context"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
)

type Repository interface {
	GetCompanyReports(context.Context, adminmodel.CompanyReportsFilter) ([]adminmodel.CompanyReport, int64, error)
	GetCompanyReportByID(context.Context, int64) (adminmodel.CompanyReport, error)
	DeleteCompanyReportByID(context.Context, int64) error
	GetUnloads(context.Context, adminmodel.UnloadsFilter) ([]adminmodel.Unload, int64, error)
	GetUnloadByID(context.Context, int64) (adminmodel.Unload, error)
	DeleteUnloadByID(context.Context, int64) error
	ListUnloadURLs(context.Context) ([]string, error)
	ListCompanyReportStorageObjects(context.Context) ([]adminmodel.StorageObject, error)
	TruncateExportTables(context.Context) error
	ListIndicatorAccessFlags(context.Context) ([]adminmodel.IndicatorAccessFlag, error)
	UpdateIndicatorAccessFlag(context.Context, adminmodel.IndicatorAccessFlag, string) (adminmodel.IndicatorAccessFlag, error)
	ListSyncRuns(context.Context, adminmodel.SyncRunsFilter) ([]adminmodel.SyncRun, int64, error)
	ListSyncTasks(context.Context, adminmodel.SyncTasksFilter) ([]adminmodel.SyncTask, int64, error)
	RetryDeadLetterSyncTasks(context.Context, []int64) (int64, error)
	SetSyncPipelinePaused(context.Context, bool) error
	ListScheduledRuns(context.Context, adminmodel.ScheduledRunsFilter) ([]adminmodel.ScheduledRun, int64, error)
	RetryScheduledRun(context.Context, int64) (adminmodel.ScheduledRun, error)
	GetScheduledRunQueueHealth(context.Context) (adminmodel.ScheduledRunQueueHealth, error)
	ListCronJobs(context.Context) ([]adminmodel.CronJob, error)
	RunCronJob(context.Context, string) (adminmodel.ScheduledRun, error)
}

type ReportStorage interface {
	DeleteFile(ctx context.Context, bucket, key string) error
	GetBucket() string
}

type Service struct {
	repository    Repository
	reportStorage ReportStorage
}

func NewService(repository Repository, reportStorage ...ReportStorage) *Service {
	var storage ReportStorage
	if len(reportStorage) > 0 {
		storage = reportStorage[0]
	}
	return &Service{repository: repository, reportStorage: storage}
}
