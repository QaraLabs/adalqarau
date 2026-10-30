package companyindicators

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	AddCompanyReportRequester(ctx context.Context, arg db.AddCompanyReportRequesterParams) (int64, error)
	GetDailyCompanyReport(ctx context.Context, arg db.GetDailyCompanyReportParams) (db.GetDailyCompanyReportRow, error)
	ListUserCompanyReports(ctx context.Context, createdBy string) ([]db.ListUserCompanyReportsRow, error)
	UpsertDailyCompanyReport(ctx context.Context, arg db.UpsertDailyCompanyReportParams) error
}
