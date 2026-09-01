package unloadexcel

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) GetDownloadURL(ctx context.Context, unloadID int64, scope export.AccessScope) (string, error) {
	const op = "unload_excel.Service.GetDownloadURL"

	object, err := s.repo.GetDownloadObject(ctx, unloadID, scope)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	expires := min(time.Until(object.ExpiresAt), DownloadURLTTL)
	if expires <= 0 {
		return "", fmt.Errorf("%s: %w", op, export.ErrUnloadNotFound)
	}
	url, err := s.s3.PresignFileDownload(ctx, object.Bucket, object.Key, expires)
	if err != nil {
		return "", fmt.Errorf("%s: presign object: %w", op, err)
	}
	return url, nil
}
