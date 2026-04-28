package super_dumping

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateDumpingContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if err := s.repo.UpdateDumpingContract(ctx, updateRequest); err != nil {
		return err
	}

	s.cache.InvalidateIndicator(ctx, "super_dumping")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
