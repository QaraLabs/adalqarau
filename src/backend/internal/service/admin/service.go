package admin

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CountAdminCompanyReports(context.Context, db.CountAdminCompanyReportsParams) (int64, error)
	CountAdminContractSyncRuns(context.Context, *string) (int64, error)
	CountAdminContractSyncTasks(context.Context, db.CountAdminContractSyncTasksParams) (int64, error)
	CountAdminRecentUserActions(context.Context, *string) (int64, error)
	CountAdminUnloads(context.Context, *string) (int64, error)
	DeleteAdminUnloadByID(context.Context, int64) (int64, error)
	DeleteCompanyReportByID(context.Context, int64) (int64, error)
	GetAdminCompanyReports(context.Context, db.GetAdminCompanyReportsParams) ([]db.CompanyReport, error)
	GetAdminRecentUserActions(context.Context, db.GetAdminRecentUserActionsParams) ([]db.GetAdminRecentUserActionsRow, error)
	GetAdminUnloadByID(context.Context, int64) (db.GetAdminUnloadByIDRow, error)
	GetAdminUnloads(context.Context, db.GetAdminUnloadsParams) ([]db.GetAdminUnloadsRow, error)
	GetCompanyReportByID(context.Context, int64) (db.CompanyReport, error)
	ListAdminContractSyncRuns(context.Context, db.ListAdminContractSyncRunsParams) ([]db.ListAdminContractSyncRunsRow, error)
	ListAdminContractSyncTasks(context.Context, db.ListAdminContractSyncTasksParams) ([]db.ContractSyncChunk, error)
	ListAdminUnloadURLs(context.Context) ([]string, error)
	ListCompanyReportStorageObjects(context.Context) ([]db.ListCompanyReportStorageObjectsRow, error)
	ListIndicatorAccessFlags(context.Context) ([]db.IndicatorAccessFlag, error)
	RetryAdminDeadLetterContractSyncTasks(context.Context, db.RetryAdminDeadLetterContractSyncTasksParams) (int64, error)
	TruncateExportTables(context.Context) error
	UpdateIndicatorAccessFlag(context.Context, db.UpdateIndicatorAccessFlagParams) (db.IndicatorAccessFlag, error)
	UpsertServiceConfig(context.Context, db.UpsertServiceConfigParams) error
}

type ReportStorage interface {
	DeleteFile(ctx context.Context, bucket, key string) error
	GetBucket() string
}

type Service struct {
	queries       Queries
	reportStorage ReportStorage
}

func NewService(queries Queries, reportStorage ...ReportStorage) *Service {
	var storage ReportStorage
	if len(reportStorage) > 0 {
		storage = reportStorage[0]
	}

	return &Service{
		queries:       queries,
		reportStorage: storage,
	}
}
