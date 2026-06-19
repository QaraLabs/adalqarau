package contractsumincrease

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateContractDiff(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "contract_sum_increase.Service.UpdateContractDiff"

	if err := s.updateContractDiff(ctx, updateRequest); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	s.cache.InvalidateIndicator(ctx, "contract_sum_increase")

	if s.telegramService != nil {
		if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	return nil
}
