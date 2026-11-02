package unloadexcel

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	const op = "unload_excel.Service.CreateUnload"

	unloadID, err := s.repo.CreateUnload(ctx, unload)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	if s.queue != nil {
		// The request is already durable; a failed wake-up only delays it
		// until the next sweep.
		if wakeErr := s.queue.WakeUnloads(ctx); wakeErr != nil {
			s.logger.WarnContext(ctx, "Unload wake-up failed", "op", op, logging.WithError(wakeErr))
		}
	}

	return unloadID, nil
}
