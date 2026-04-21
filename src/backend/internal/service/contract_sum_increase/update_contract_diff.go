package contract_sum_increase

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateContractDiff(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if err := s.repo.UpdateContractDiff(ctx, updateRequest); err != nil {
		return err
	}

	// Invalidate caches
	_ = s.cache.Invalidate(ctx, "daca:contract_sum_increase:*")
	_ = s.cache.Invalidate(ctx, "daca:visualization:*")
	_ = s.cache.Invalidate(ctx, "daca:home:*")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
