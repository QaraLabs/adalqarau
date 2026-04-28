package accelerated_payments

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateProblematicContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if err := s.repo.UpdateProblematicContract(ctx, updateRequest); err != nil {
		return err
	}

	s.cache.InvalidateIndicator(ctx, "accelerated_payments")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
