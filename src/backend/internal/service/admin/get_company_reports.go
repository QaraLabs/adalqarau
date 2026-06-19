package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/samber/lo"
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
			human_error.MsgAccessDeniedAuthenticationRequired,
		)
	}

	if !ctxInfo.Roles.IsAdmin() {
		return CompanyReportsResult{}, human_error.AccessDenied(
			nil,
			human_error.MsgAccessDeniedAdminRequired,
		)
	}

	offset := (filter.Page - 1) * filter.Limit

	rows, err := s.queries.GetAdminCompanyReports(ctx, db.GetAdminCompanyReportsParams{
		Bin:         lo.EmptyableToPtr(filter.Bin),
		IsDeleted:   filter.IsDeleted,
		LimitCount:  filter.Limit,
		OffsetCount: offset,
	})
	if err != nil {
		return CompanyReportsResult{}, fmt.Errorf("%s: query reports: %w", op, err)
	}

	total, err := s.queries.CountAdminCompanyReports(ctx, db.CountAdminCompanyReportsParams{
		Bin:       lo.EmptyableToPtr(filter.Bin),
		IsDeleted: filter.IsDeleted,
	})
	if err != nil {
		return CompanyReportsResult{}, fmt.Errorf("%s: count reports: %w", op, err)
	}

	reports := make([]CompanyReport, len(rows))
	for i, row := range rows {
		reports[i] = CompanyReport{
			ID:              row.ID,
			Bin:             row.Bin,
			ReportDate:      row.ReportDate.Time,
			RegionsScope:    row.RegionsScope,
			IndicatorsScope: row.IndicatorsScope,
			Bucket:          row.Bucket,
			ObjectKey:       row.ObjectKey,
			CreatedBy:       row.CreatedBy,
			CreatedAt:       row.CreatedAt.Time,
			UpdatedAt:       row.UpdatedAt.Time,
			IsDeleted:       row.IsDeleted,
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
