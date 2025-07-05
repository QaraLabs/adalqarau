package dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) UpdateDumpingContract(
	ctx context.Context,
	updateRequest models.UpdateRequest,
) error {
	if err := s.repo.UpdateDumpingContract(ctx, updateRequest); err != nil {
		return err
	}

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
