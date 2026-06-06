package accelerated_payments

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateProblematicContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "accelerated_payments.Service.UpdateProblematicContract"

	if err := s.repo.UpdateProblematicContract(ctx, updateRequest); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	s.cache.InvalidateIndicator(ctx, "accelerated_payments")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
