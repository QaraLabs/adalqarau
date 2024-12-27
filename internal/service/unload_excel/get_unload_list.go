package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) GetUnloadList(ctx context.Context) ([]models.Unload, error) {
	unloads, err := s.repo.GetUnloadList(ctx)
	if err != nil {
		return nil, err
	}
	return unloads, nil
}

func (s *Service) GetUnloadListByLogin(ctx context.Context, login string) ([]models.Unload, error) {
	unloads, err := s.repo.GetUnloadListByLogin(ctx, login)
	if err != nil {
		return nil, err
	}
	return unloads, nil
}
