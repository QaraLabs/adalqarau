package admin

import (
	"context"
	"fmt"
	"log/slog"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
)

type Repository interface {
	GetCompanyReports(context.Context, adminmodel.CompanyReportsFilter) ([]adminmodel.CompanyReport, int64, error)
	GetCompanyReportByID(context.Context, int64) (adminmodel.CompanyReport, error)
	DeleteCompanyReportByID(context.Context, int64, string) error
	GetUnloads(context.Context, adminmodel.UnloadsFilter) ([]adminmodel.Unload, int64, error)
	GetUnloadByID(context.Context, int64) (adminmodel.Unload, error)
	DeleteUnloadByID(context.Context, int64, string) error
	DeleteAllExportsAndQueue(context.Context, string) error
	ListQueuedExportObjects(context.Context, int32) ([]adminmodel.StorageObject, error)
	ClearQueuedExportObject(context.Context, int64) error
	ListIndicatorAccessFlags(context.Context) ([]adminmodel.IndicatorAccessFlag, error)
	UpdateIndicatorAccessFlag(context.Context, adminmodel.IndicatorAccessFlag, string) (adminmodel.IndicatorAccessFlag, error)
	ListSyncRuns(context.Context, adminmodel.SyncRunsFilter) ([]adminmodel.SyncRun, int64, error)
	IsSyncPipelinePaused(context.Context) (bool, error)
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
	logger        *slog.Logger
	repository    Repository
	reportStorage ReportStorage
}

type Dependencies struct {
	Logger        *slog.Logger
	Repository    Repository
	ReportStorage ReportStorage
}

func NewService(dependencies Dependencies) (*Service, error) {
	if dependencies.Repository == nil {
		return nil, fmt.Errorf("admin.NewService: repository is required")
	}
	if dependencies.ReportStorage == nil {
		return nil, fmt.Errorf("admin.NewService: report storage is required")
	}
	if dependencies.Logger == nil {
		return nil, fmt.Errorf("admin.NewService: logger is required")
	}
	return &Service{
		logger:        dependencies.Logger,
		repository:    dependencies.Repository,
		reportStorage: dependencies.ReportStorage,
	}, nil
}
