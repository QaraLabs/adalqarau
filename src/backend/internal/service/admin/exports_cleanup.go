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

func (s *Service) DeleteUnload(ctx context.Context, unloadID int64) error {
	const op = "admin.Service.DeleteUnload"

	if unloadID <= 0 {
		return apperror.BadRequest(nil, apperror.ReasonInvalidUnloadID)
	}

	if err := s.ensureAdmin(ctx); err != nil {
		return err
	}

	unload, err := s.repository.GetUnloadByID(ctx, unloadID)
	if err != nil {
		if errors.Is(err, adminmodel.ErrNotFound) {
			return apperror.NotFound(err, apperror.ReasonUnloadNotFound)
		}
		return fmt.Errorf("%s: get unload: %w", op, err)
	}

	bucket := strings.TrimSpace(unload.OutputBucket)
	if bucket == "" {
		bucket = s.reportStorage.GetBucket()
	}
	key := strings.TrimSpace(unload.OutputKey)
	if key != "" {
		if err = s.reportStorage.DeleteFile(ctx, bucket, key); err != nil {
			return fmt.Errorf("%s: delete unload file: %w", op, err)
		}
	}

	if err = s.repository.DeleteUnloadByID(ctx, unloadID); err != nil {
		if errors.Is(err, adminmodel.ErrNotFound) {
			return apperror.NotFound(err, apperror.ReasonUnloadNotFound)
		}
		return fmt.Errorf("%s: delete unload row: %w", op, err)
	}

	return nil
}

func (s *Service) ClearAllExports(ctx context.Context) (int64, error) {
	const op = "admin.Service.ClearAllExports"

	if err := s.ensureAdmin(ctx); err != nil {
		return 0, err
	}

	unloadObjects, err := s.repository.ListUnloadStorageObjects(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: list unload objects: %w", op, err)
	}

	reportObjects, err := s.repository.ListCompanyReportStorageObjects(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: list report objects: %w", op, err)
	}

	deletedFiles := int64(0)

	for _, object := range unloadObjects {
		bucket := strings.TrimSpace(object.Bucket)
		if bucket == "" {
			bucket = s.reportStorage.GetBucket()
		}
		key := strings.TrimSpace(object.Key)
		if key == "" {
			continue
		}

		if err = s.reportStorage.DeleteFile(ctx, bucket, key); err != nil {
			return deletedFiles, fmt.Errorf("%s: delete unload file: %w", op, err)
		}
		deletedFiles++
	}

	for _, object := range reportObjects {
		bucket := strings.TrimSpace(object.Bucket)
		if bucket == "" {
			bucket = s.reportStorage.GetBucket()
		}
		key := strings.TrimSpace(object.Key)
		if key == "" {
			continue
		}

		if err = s.reportStorage.DeleteFile(ctx, bucket, key); err != nil {
			return deletedFiles, fmt.Errorf("%s: delete report file: %w", op, err)
		}
		deletedFiles++
	}

	if err = s.repository.TruncateExportTables(ctx); err != nil {
		return deletedFiles, fmt.Errorf("%s: truncate exports tables: %w", op, err)
	}

	return deletedFiles, nil
}

func (s *Service) ensureAdmin(ctx context.Context) error {
	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return apperror.AccessDenied(err, apperror.ReasonAuthenticationRequired)
	}

	if !ctxInfo.Roles.IsAdmin() {
		return apperror.AccessDenied(nil, apperror.ReasonAdminRequired)
	}

	return nil
}
