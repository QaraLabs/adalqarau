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

	_ = s.cache.Invalidate(ctx, "daca:minimal_dumping:*")
	_ = s.cache.Invalidate(ctx, "daca:visualization:*")
	_ = s.cache.Invalidate(ctx, "daca:home:*")

	if err = s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
