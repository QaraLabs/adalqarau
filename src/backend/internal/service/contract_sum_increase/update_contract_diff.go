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

	s.cache.InvalidateIndicator(ctx, "contract_sum_increase")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
