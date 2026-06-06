package joint_bidders

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

// UpdateFrequentCobidder updates the status and reason for a frequent co-bidder pair.
func (s *Service) UpdateFrequentCobidder(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "joint_bidders.Service.UpdateFrequentCobidder"

	if err := s.repo.UpdateFrequentCobidder(ctx, updateRequest); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	s.cache.InvalidateIndicator(ctx, "joint_bidders")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
