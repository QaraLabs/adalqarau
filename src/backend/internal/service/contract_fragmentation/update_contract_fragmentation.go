package contract_fragmentation

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateContractFragmentation(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if err := s.repo.UpdateContractFragmentation(ctx, updateRequest); err != nil {
		return err
	}

	s.cache.InvalidateIndicator(ctx, "contract_fragmentation")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
