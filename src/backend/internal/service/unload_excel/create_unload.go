package unload_excel

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	unloadID, err := s.repo.CreateUnload(ctx, unload)
	if err != nil {
		return 0, err
	}

	unload.ID = unloadID
	if notifyErr := s.telegram.NotifyUnloadCreated(ctx, unload); notifyErr != nil {
		logger.Error(
			ctx,
			"Failed to send telegram notification for unload creation",
			logger.WithError(notifyErr),
		)
	}

	return unloadID, nil
}
