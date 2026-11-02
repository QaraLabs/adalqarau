package admin

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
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

	if err = s.repository.DeleteCompanyReportByID(ctx, reportID, s.reportStorage.GetBucket()); err != nil {
		if errors.Is(err, adminmodel.ErrNotFound) {
			return apperror.NotFound(err, apperror.ReasonReportNotFound)
		}
		return fmt.Errorf("%s: delete report row: %w", op, err)
	}

	_, err = s.deleteQueuedExportObjects(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "Queued export cleanup will retry", logging.WithError(err))
	}
	return nil
}
