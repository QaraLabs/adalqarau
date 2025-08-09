package minimal_dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/common"
)

func (s *Service) UpdateMinimalDumpingContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	err := s.repo.UpdateMinimalDumpingContract(ctx, updateRequest)
	if err != nil {
		return err
	}

	if err = s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}
