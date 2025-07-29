package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/common"
)

func (s *Service) UpdateProblematicContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if err := s.repo.UpdateProblematicContract(ctx, updateRequest); err != nil {
		return err
	}

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
