package admin

import (
	"context"

	adminrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/admin"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"

type Repository interface {
	GetRecentUserActions(
		ctx context.Context,
		filter adminrepo.UserActionsFilter,
	) ([]adminrepo.UserAction, int64, error)
	GetUnloads(ctx context.Context, filter adminrepo.UnloadsFilter) ([]adminrepo.Unload, error)
	CountUnloads(ctx context.Context, filter adminrepo.UnloadsFilter) (int64, error)
	GetCompanyReports(
		ctx context.Context,
		filter adminrepo.CompanyReportsFilter,
	) ([]adminrepo.CompanyReport, error)
	CountCompanyReports(ctx context.Context, filter adminrepo.CompanyReportsFilter) (int64, error)
	GetCompanyReportByID(ctx context.Context, reportID int64) (*adminrepo.CompanyReport, error)
	DeleteCompanyReportByID(ctx context.Context, reportID int64) error
	GetUnloadByID(ctx context.Context, unloadID int64) (*adminrepo.Unload, error)
	DeleteUnloadByID(ctx context.Context, unloadID int64) error
	ListUnloadURLs(ctx context.Context) ([]string, error)
	ListCompanyReportStorageObjects(ctx context.Context) ([]adminrepo.StorageObject, error)
	TruncateExportsTables(ctx context.Context) error
}

type ReportStorage interface {
	DeleteFile(ctx context.Context, bucket, key string) error
	GetBucket() string
}

type Service struct {
	repo          Repository
	reportStorage ReportStorage
}

func NewService(repo Repository, reportStorage ...ReportStorage) *Service {
	var storage ReportStorage
	if len(reportStorage) > 0 {
		storage = reportStorage[0]
	}

	return &Service{
		repo:          repo,
		reportStorage: storage,
	}
}
