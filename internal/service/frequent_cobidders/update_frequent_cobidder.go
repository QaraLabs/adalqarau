package frequent_cobidders

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/common"
)

// UpdateFrequentCobidder updates the status and reason for a frequent co-bidder pair.
func (s *Service) UpdateFrequentCobidder(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if err := s.repo.UpdateFrequentCobidder(ctx, updateRequest); err != nil {
		return err
	}

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
