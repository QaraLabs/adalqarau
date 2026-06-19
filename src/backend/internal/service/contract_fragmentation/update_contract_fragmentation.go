package contractfragmentation

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateContractFragmentation(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "contract_fragmentation.Service.UpdateContractFragmentation"

	if err := s.updateContractFragmentation(ctx, updateRequest); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if s.cache != nil {
		s.cache.InvalidateIndicator(ctx, "contract_fragmentation")
	}

	if s.telegramService != nil {
		if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	return nil
}
