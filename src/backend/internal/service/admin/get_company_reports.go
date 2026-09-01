package admin

import (
	"context"
	"fmt"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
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
	pagination, err := normalizeAdminPagination(filter.Page, filter.Limit)
	if err != nil {
		return CompanyReportsResult{}, err
	}
	filter.Page, filter.Limit = pagination.Page, pagination.Limit
	filter.Offset = int64(pagination.Offset)
	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return CompanyReportsResult{}, apperror.AccessDenied(err, apperror.ReasonAuthenticationRequired)
	}
	if !ctxInfo.Roles.IsAdmin() {
		return CompanyReportsResult{}, apperror.AccessDenied(nil, apperror.ReasonAdminRequired)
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
