package unload_excel

import (
	"context"
	"fmt"
)

func (s *Service) GetDownloadURL(ctx context.Context, unloadID int64) (string, error) {
	const op = "unload_excel.Service.GetDownloadURL"

	url, err := s.repo.GetDownloadURL(ctx, unloadID)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	return url, nil
}
