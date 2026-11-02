package admin

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
)

type CompanyReport = adminmodel.CompanyReport
type CompanyReportsFilter = adminmodel.CompanyReportsFilter
type CompanyReportsResult struct {
	Reports                   []CompanyReport
	TotalCount                int64
	CurrentPage, CurrentLimit int32
}

func (s *Service) GetCompanyReports(ctx context.Context, filter CompanyReportsFilter) (CompanyReportsResult, error) {
	pagination, err := normalizeAdminPagination(filter.Page, filter.Limit)
	if err != nil {
		return CompanyReportsResult{}, err
	}
	filter.Page, filter.Limit = pagination.Page, pagination.Limit
	filter.Offset = int64(pagination.Offset)
	ctxInfo, err := authctx.GetContextInfo(ctx)
	if err != nil {
		return CompanyReportsResult{}, apperror.AccessDenied(err, apperror.ReasonAuthenticationRequired)
	}
	if !ctxInfo.Roles.IsAdmin() {
		return CompanyReportsResult{}, apperror.AccessDenied(nil, apperror.ReasonAdminRequired)
	}
	reports, total, err := s.repository.GetCompanyReports(ctx, filter)
	if err != nil {
		return CompanyReportsResult{}, err
	}
	return CompanyReportsResult{Reports: reports, TotalCount: total, CurrentPage: filter.Page, CurrentLimit: filter.Limit}, nil
}
