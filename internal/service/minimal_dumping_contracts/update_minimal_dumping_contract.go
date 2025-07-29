package minimal_dumping_contracts

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/common"

	"github.com/rs/zerolog/log"
)

func (s *Service) UpdateMinimalDumpingContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	err := s.repo.UpdateMinimalDumpingContract(ctx, updateRequest)
	if err != nil {
		return fmt.Errorf("failed to update minimal dumping contract: %w", err)
	}

	// Notify about the status change
	if s.telegramService != nil {
		if notifyErr := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); notifyErr != nil {
			// Log the error but don't fail the update
			log.Warn().Err(notifyErr).Msg("Failed to send telegram notification")
		}
	}

	return nil
}
