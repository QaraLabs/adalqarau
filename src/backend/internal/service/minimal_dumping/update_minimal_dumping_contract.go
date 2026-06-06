package minimal_dumping

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateMinimalDumpingContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "minimal_dumping.Service.UpdateMinimalDumpingContract"

	err := s.repo.UpdateMinimalDumpingContract(ctx, updateRequest)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	s.cache.InvalidateIndicator(ctx, "minimal_dumping")

	if err = s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
