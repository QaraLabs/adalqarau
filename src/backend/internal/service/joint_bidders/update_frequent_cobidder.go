package joint_bidders

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

// UpdateFrequentCobidder updates the status and reason for a frequent co-bidder pair.
func (s *Service) UpdateFrequentCobidder(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if err := s.repo.UpdateFrequentCobidder(ctx, updateRequest); err != nil {
		return err
	}

	s.cache.InvalidateIndicator(ctx, "joint_bidders")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
