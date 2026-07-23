package unloadexcel

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) GetDownloadURL(ctx context.Context, unloadID int64, scope export.AccessScope) (string, error) {
	const op = "unload_excel.Service.GetDownloadURL"

	url, err := s.repo.GetDownloadURL(ctx, unloadID, scope)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	return url, nil
}
