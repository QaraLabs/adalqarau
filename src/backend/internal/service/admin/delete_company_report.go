package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (s *Service) DeleteCompanyReport(ctx context.Context, reportID int64) error {
	const op = "admin.Service.DeleteCompanyReport"

	if reportID <= 0 {
		return human_error.BadRequest(nil, "Некорректный идентификатор отчета")
	}

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return human_error.AccessDenied(err, human_error.MsgAccessDeniedAuthenticationRequired)
	}

	if !ctxInfo.Roles.IsAdmin() {
		return human_error.AccessDenied(
			nil,
			human_error.MsgAccessDeniedAdminRequired,
		)
	}

	if s.reportStorage == nil {
		return human_error.Internal(nil, "Хранилище отчетов не настроено")
	}

	report, err := s.repository.GetCompanyReportByID(ctx, reportID)
	if err != nil {
		if errors.Is(err, adminmodel.ErrNotFound) {
			return human_error.NotFound(err, "Отчет не найден")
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
			return human_error.NotFound(err, "Отчет не найден")
		}
		return fmt.Errorf("%s: delete report row: %w", op, err)
	}

	return nil
}
