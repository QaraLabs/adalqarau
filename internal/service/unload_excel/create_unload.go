package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) CreateUnload(ctx context.Context, unload models.Unload) (int64, error) {
	unloadID, err := s.repo.CreateUnload(ctx, unload)
	if err != nil {
		return 0, err
	}
	return unloadID, nil
}
