package admin

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const storagePathParts = 2

func (s *Service) DeleteUnload(ctx context.Context, unloadID int64) error {
	const op = "admin.Service.DeleteUnload"

	if unloadID <= 0 {
		return human_error.BadRequest(nil, "Некорректный идентификатор выгрузки")
	}

	if err := s.ensureAdmin(ctx); err != nil {
		return err
	}

	if s.reportStorage == nil {
		return human_error.Internal(nil, "Хранилище отчетов не настроено")
	}

	unload, err := s.repository.GetUnloadByID(ctx, unloadID)
	if err != nil {
		if errors.Is(err, adminmodel.ErrNotFound) {
			return human_error.NotFound(err, "Выгрузка не найдена")
		}
		return fmt.Errorf("%s: get unload: %w", op, err)
	}

	bucket, key := parseStorageObjectFromURL(
		strings.TrimSpace(unload.URL),
		s.reportStorage.GetBucket(),
	)
	if key != "" {
		if err = s.reportStorage.DeleteFile(ctx, bucket, key); err != nil {
			return fmt.Errorf("%s: delete unload file: %w", op, err)
		}
	}

	if err = s.repository.DeleteUnloadByID(ctx, unloadID); err != nil {
		if errors.Is(err, adminmodel.ErrNotFound) {
			return human_error.NotFound(err, "Выгрузка не найдена")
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

	if s.reportStorage == nil {
		return 0, human_error.Internal(nil, "Хранилище отчетов не настроено")
	}

	unloadURLs, err := s.repository.ListUnloadURLs(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: list unload urls: %w", op, err)
	}

	reportObjects, err := s.repository.ListCompanyReportStorageObjects(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: list report objects: %w", op, err)
	}

	deletedFiles := int64(0)

	for _, rawURL := range unloadURLs {
		bucket, key := parseStorageObjectFromURL(
			strings.TrimSpace(rawURL),
			s.reportStorage.GetBucket(),
		)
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
		return human_error.AccessDenied(err, human_error.MsgAccessDeniedAuthenticationRequired)
	}

	if !ctxInfo.Roles.IsAdmin() {
		return human_error.AccessDenied(nil, human_error.MsgAccessDeniedAdminRequired)
	}

	return nil
}

func parseStorageObjectFromURL(rawURL string, defaultBucket string) (string, string) {
	bucket := strings.TrimSpace(defaultBucket)
	if strings.TrimSpace(rawURL) == "" {
		return bucket, ""
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return bucket, ""
	}

	path := strings.Trim(parsed.Path, "/")
	if path == "" {
		return bucket, ""
	}

	if bucket != "" {
		needle := "/" + bucket + "/"
		idx := strings.Index("/"+path+"/", needle)
		if idx >= 0 {
			start := idx + len(needle)
			withSlashes := "/" + path + "/"
			key := strings.Trim(withSlashes[start:len(withSlashes)-1], "/")
			return bucket, key
		}
	}

	parts := strings.SplitN(path, "/", storagePathParts)
	if len(parts) < storagePathParts {
		return bucket, ""
	}

	parsedBucket := strings.TrimSpace(parts[0])
	if parsedBucket != "" {
		bucket = parsedBucket
	}

	return bucket, strings.TrimSpace(parts[1])
}
