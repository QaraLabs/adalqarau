package admin

import (
	"context"
	"fmt"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

type CompanyReport = adminmodel.CompanyReport
type CompanyReportsFilter = adminmodel.CompanyReportsFilter
type CompanyReportsResult struct {
	Reports                               []CompanyReport
	TotalCount                            int64
	CurrentPage, TotalPages, CurrentLimit int32
}

func (s *Service) GetCompanyReports(ctx context.Context, filter CompanyReportsFilter) (CompanyReportsResult, error) {
	const op = "admin.Service.GetCompanyReports"
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return CompanyReportsResult{}, human_error.AccessDenied(err, human_error.MsgAccessDeniedAuthenticationRequired)
	}
	if !ctxInfo.Roles.IsAdmin() {
		return CompanyReportsResult{}, human_error.AccessDenied(nil, human_error.MsgAccessDeniedAdminRequired)
	}
	reports, total, err := s.repository.GetCompanyReports(ctx, filter)
	if err != nil {
		return CompanyReportsResult{}, fmt.Errorf("%s: %w", op, err)
	}
	return CompanyReportsResult{Reports: reports, TotalCount: total, CurrentPage: filter.Page, TotalPages: totalPages(total, filter.Limit), CurrentLimit: filter.Limit}, nil
}

func totalPages(total int64, limit int32) int32 {
	if total <= 0 || limit <= 0 {
		return 0
	}
	return int32((total + int64(limit) - 1) / int64(limit))
}
