package minimal_dumping

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateMinimalDumpingContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	err := s.repo.UpdateMinimalDumpingContract(ctx, updateRequest)
	if err != nil {
		return err
	}

	s.cache.InvalidateIndicator(ctx, "minimal_dumping")

	if err = s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
