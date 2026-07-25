package jointbidders

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateFrequentCobidder(ctx context.Context, request common.UpdateRequest) error {
	const op = "joint_bidders.Service.UpdateFrequentCobidder"
	if err := s.repository.Update(ctx, request); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	s.cache.InvalidateIndicator(ctx, "joint_bidders")
	if s.telegramService == nil {
		return nil
	}
	if err := s.telegramService.NotifyCloseIndicator(ctx, request); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
