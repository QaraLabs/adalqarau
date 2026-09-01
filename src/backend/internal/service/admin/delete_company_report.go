package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func (s *Service) DeleteCompanyReport(ctx context.Context, reportID int64) error {
	const op = "admin.Service.DeleteCompanyReport"

	if reportID <= 0 {
		return apperror.BadRequest(nil, apperror.ReasonInvalidReportID)
	}

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return apperror.AccessDenied(err, apperror.ReasonAuthenticationRequired)
	}

	if !ctxInfo.Roles.IsAdmin() {
		return apperror.AccessDenied(
			nil,
			apperror.ReasonAdminRequired,
		)
	}

	report, err := s.repository.GetCompanyReportByID(ctx, reportID)
	if err != nil {
		if errors.Is(err, adminmodel.ErrNotFound) {
			return apperror.NotFound(err, apperror.ReasonReportNotFound)
		}
		return fmt.Errorf("%s: get report metadata: %w", op, err)
	}

	if report.IsDeleted {
		return nil
	}

	bucket := strings.TrimSpace(report.Bucket)
	if bucket == "" {
		bucket = s.reportStorage.GetBucket()
	}

	objectKey := strings.TrimSpace(report.ObjectKey)
	if objectKey != "" {
		if err = s.reportStorage.DeleteFile(ctx, bucket, objectKey); err != nil {
			return fmt.Errorf("%s: delete report file: %w", op, err)
		}
	}

	if err = s.repository.DeleteCompanyReportByID(ctx, reportID); err != nil {
		if errors.Is(err, adminmodel.ErrNotFound) {
			return apperror.NotFound(err, apperror.ReasonReportNotFound)
		}
		return fmt.Errorf("%s: delete report row: %w", op, err)
	}

	return nil
}
