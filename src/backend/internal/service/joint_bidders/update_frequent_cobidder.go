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

	_ = s.cache.Invalidate(ctx, "daca:joint_bidders:*")
	_ = s.cache.Invalidate(ctx, "daca:visualization:*")
	_ = s.cache.Invalidate(ctx, "daca:home:*")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
