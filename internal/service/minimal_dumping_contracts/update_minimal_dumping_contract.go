package minimal_dumping_contracts

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/internal/model/common"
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
			logger.Warn(ctx, "Failed to send telegram notification", logger.WithError(notifyErr))
		}
	}

	return nil
}
