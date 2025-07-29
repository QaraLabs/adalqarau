package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/rs/zerolog/log"
)

func (s *Service) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	unloadID, err := s.repo.CreateUnload(ctx, unload)
	if err != nil {
		return 0, err
	}

	unload.ID = unloadID
	if notifyErr := s.telegram.NotifyUnloadCreated(ctx, unload); notifyErr != nil {
		log.Error().Err(notifyErr).Msg("Failed to send telegram notification for unload creation")
	}

	return unloadID, nil
}
