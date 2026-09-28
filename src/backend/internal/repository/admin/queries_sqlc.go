package admin

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CountAdminCompanyReports(context.Context, db.CountAdminCompanyReportsParams) (int64, error)
	CountAdminContractSyncRuns(context.Context, *string) (int64, error)
	CountAdminContractSyncTasks(context.Context, db.CountAdminContractSyncTasksParams) (int64, error)
	CountAdminUnloads(context.Context, *string) (int64, error)
	CountAdminScheduledRuns(context.Context, db.CountAdminScheduledRunsParams) (int64, error)
	DeleteAdminUnloadByID(context.Context, db.DeleteAdminUnloadByIDParams) (int64, error)
	DeleteAdminCompanyReportByID(context.Context, db.DeleteAdminCompanyReportByIDParams) (int64, error)
	DeleteAllExportsAndQueue(context.Context, string) (int32, error)
	ListQueuedExportObjects(context.Context, int32) ([]db.ExportObjectCleanupQueue, error)
	ClearQueuedExportObject(context.Context, int64) (int64, error)
	DeleteCompanyReportByID(context.Context, int64) (int64, error)
	GetAdminCompanyReports(context.Context, db.GetAdminCompanyReportsParams) ([]db.GetAdminCompanyReportsRow, error)
	GetAdminUnloadByID(context.Context, int64) (db.GetAdminUnloadByIDRow, error)
	GetAdminUnloads(context.Context, db.GetAdminUnloadsParams) ([]db.GetAdminUnloadsRow, error)
	GetCompanyReportByID(context.Context, int64) (db.GetCompanyReportByIDRow, error)
	GetServiceConfigByKey(context.Context, string) (db.ServiceConfig, error)
	ListAdminContractSyncRuns(context.Context, db.ListAdminContractSyncRunsParams) ([]db.ListAdminContractSyncRunsRow, error)
	ListAdminContractSyncTasks(context.Context, db.ListAdminContractSyncTasksParams) ([]db.ContractSyncChunk, error)
	ListIndicatorAccessFlags(context.Context) ([]db.IndicatorAccessFlag, error)
	ListAdminScheduledRuns(context.Context, db.ListAdminScheduledRunsParams) ([]db.ScheduledRun, error)
	ListAdminCronJobs(context.Context) ([]db.ListAdminCronJobsRow, error)
	ListOperationalProcessHeartbeats(context.Context) ([]db.OperationalProcessHeartbeat, error)
	GetAdminScheduledRunQueueHealth(context.Context) (db.GetAdminScheduledRunQueueHealthRow, error)
	RetryAdminScheduledRun(context.Context, int64) (db.ScheduledRun, error)
	RunAdminCronJob(context.Context, string) (db.ScheduledRun, error)
	RetryAdminDeadLetterContractSyncTasks(context.Context, db.RetryAdminDeadLetterContractSyncTasksParams) (int64, error)
	UpdateIndicatorAccessFlag(context.Context, db.UpdateIndicatorAccessFlagParams) (db.IndicatorAccessFlag, error)
	UpsertServiceConfig(context.Context, db.UpsertServiceConfigParams) error
}
