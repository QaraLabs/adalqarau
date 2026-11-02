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

func (s *Service) DeleteUnload(ctx context.Context, unloadID int64) error {
	const op = "admin.Service.DeleteUnload"

	if unloadID <= 0 {
		return apperror.BadRequest(nil, apperror.ReasonInvalidUnloadID)
	}

	if err := s.ensureAdmin(ctx); err != nil {
		return err
	}

	_, err := s.repository.GetUnloadByID(ctx, unloadID)
	if err != nil {
		if errors.Is(err, adminmodel.ErrNotFound) {
			return apperror.NotFound(err, apperror.ReasonUnloadNotFound)
		}
		return fmt.Errorf("%s: get unload: %w", op, err)
	}

	if err = s.repository.DeleteUnloadByID(ctx, unloadID, s.reportStorage.GetBucket()); err != nil {
		if errors.Is(err, adminmodel.ErrNotFound) {
			return apperror.NotFound(err, apperror.ReasonUnloadNotFound)
		}
		return fmt.Errorf("%s: delete unload row: %w", op, err)
	}

	_, err = s.deleteQueuedExportObjects(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "Queued export cleanup will retry", logging.WithError(err))
	}
	return nil
}

func (s *Service) ClearAllExports(ctx context.Context) (int64, error) {
	const op = "admin.Service.ClearAllExports"

	if err := s.ensureAdmin(ctx); err != nil {
		return 0, err
	}

	if err := s.repository.DeleteAllExportsAndQueue(ctx, s.reportStorage.GetBucket()); err != nil {
		return 0, fmt.Errorf("%s: delete export rows: %w", op, err)
	}
	deleted, err := s.deleteQueuedExportObjects(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "Queued export cleanup will retry", logging.WithError(err))
	}
	return deleted, nil
}

func (s *Service) deleteQueuedExportObjects(ctx context.Context) (int64, error) {
	var deleted int64
	for {
		objects, err := s.repository.ListQueuedExportObjects(ctx, 100)
		if err != nil {
			return deleted, fmt.Errorf("admin.Service.deleteQueuedExportObjects: list: %w", err)
		}
		for _, object := range objects {
			if err = s.reportStorage.DeleteFile(ctx, object.Bucket, object.Key); err != nil {
				return deleted, fmt.Errorf("admin.Service.deleteQueuedExportObjects: delete file: %w", err)
			}
			if err = s.repository.ClearQueuedExportObject(ctx, object.ID); err != nil {
				return deleted, fmt.Errorf("admin.Service.deleteQueuedExportObjects: clear queue: %w", err)
			}
			deleted++
		}
		if len(objects) < 100 {
			return deleted, nil
		}
	}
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
