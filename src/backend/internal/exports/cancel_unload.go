package exports

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) CancelUnload(ctx context.Context, unloadID int64, scope export.AccessScope) error {
	err := s.repo.CancelUnload(ctx, unloadID, scope)
	if err != nil {
		return err
	}
	return nil
}
