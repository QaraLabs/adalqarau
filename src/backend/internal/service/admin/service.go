package admin

import (
	"context"

	adminrepo "github.com/DACA-Project/daca/src/backend/internal/repository/admin"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"

// Repository defines the interface for admin data access.
type Repository interface {
	GetTableStats(ctx context.Context) ([]adminrepo.TableStats, error)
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

// TableStats represents statistics for a database table.
type TableStats struct {
	Name     string
	RowCount int64
}

// GetTableStats returns row counts for all database tables.
func (s *Service) GetTableStats(ctx context.Context) ([]TableStats, error) {
	repoStats, err := s.repo.GetTableStats(ctx)
	if err != nil {
		return nil, err
	}

	stats := make([]TableStats, len(repoStats))
	for i, rs := range repoStats {
		stats[i] = TableStats{
			Name:     rs.Name,
			RowCount: rs.RowCount,
		}
	}

	return stats, nil
}
