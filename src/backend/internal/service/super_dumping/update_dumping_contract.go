package super_dumping

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateDumpingContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "super_dumping.Service.UpdateDumpingContract"

	if err := s.repo.UpdateDumpingContract(ctx, updateRequest); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	s.cache.InvalidateIndicator(ctx, "super_dumping")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
