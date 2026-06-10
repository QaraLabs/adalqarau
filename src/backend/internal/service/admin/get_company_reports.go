package admin

import (
	"context"
	"fmt"
	"time"

	adminrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/admin"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

type CompanyReport struct {
	ID              int64
	Bin             string
	ReportDate      time.Time
	RegionsScope    string
	IndicatorsScope string
	Bucket          string
	ObjectKey       string
	CreatedBy       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	IsDeleted       bool
}

type CompanyReportsFilter struct {
	Bin       string
	IsDeleted *bool
	Page      int32
	Limit     int32
}

type CompanyReportsResult struct {
	Reports      []CompanyReport
	TotalCount   int64
	CurrentPage  int32
	TotalPages   int32
	CurrentLimit int32
}

func (s *Service) GetCompanyReports(
	ctx context.Context,
	filter CompanyReportsFilter,
) (CompanyReportsResult, error) {
	const op = "admin.Service.GetCompanyReports"

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return CompanyReportsResult{}, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется аутентификация",
		)
	}

	if !ctxInfo.Roles.IsAdmin() {
		return CompanyReportsResult{}, human_error.AccessDenied(
			nil,
			"Доступ запрещен: требуются права администратора",
		)
	}

	offset := (filter.Page - 1) * filter.Limit

	repoFilter := adminrepo.CompanyReportsFilter{
		Bin:       filter.Bin,
		IsDeleted: filter.IsDeleted,
		Limit:     filter.Limit,
		Offset:    offset,
	}

	repoReports, err := s.repo.GetCompanyReports(ctx, repoFilter)
	if err != nil {
		return CompanyReportsResult{}, fmt.Errorf("%s: %w", op, err)
	}

	total, err := s.repo.CountCompanyReports(ctx, repoFilter)
	if err != nil {
		return CompanyReportsResult{}, fmt.Errorf("%s: %w", op, err)
	}

	reports := make([]CompanyReport, len(repoReports))
	for i, rr := range repoReports {
		reports[i] = CompanyReport{
			ID:              rr.ID,
			Bin:             rr.Bin,
			ReportDate:      rr.ReportDate,
			RegionsScope:    rr.RegionsScope,
			IndicatorsScope: rr.IndicatorsScope,
			Bucket:          rr.Bucket,
			ObjectKey:       rr.ObjectKey,
			CreatedBy:       rr.CreatedBy,
			CreatedAt:       rr.CreatedAt,
			UpdatedAt:       rr.UpdatedAt,
			IsDeleted:       rr.IsDeleted,
		}
	}

	totalPages := int32(0)
	if total > 0 {
		totalPages = int32((total + int64(filter.Limit) - 1) / int64(filter.Limit))
	}

	return CompanyReportsResult{
		Reports:      reports,
		TotalCount:   total,
		CurrentPage:  filter.Page,
		TotalPages:   totalPages,
		CurrentLimit: filter.Limit,
	}, nil
}
