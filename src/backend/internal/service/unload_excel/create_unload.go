package unloadexcel

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	const op = "unload_excel.Service.CreateUnload"

	unloadID, err := s.repo.CreateUnload(ctx, unload)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return unloadID, nil
}
