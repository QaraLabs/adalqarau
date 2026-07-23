package unloadexcel

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) CancelUnload(ctx context.Context, unloadID int64, scope export.AccessScope) error {
	const op = "unload_excel.Service.CancelUnload"

	err := s.repo.CancelUnload(ctx, unloadID, scope)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
