package unload_excel

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) GetUnloadList(ctx context.Context) ([]export.Unload, error) {
	unloads, err := s.repo.GetUnloadList(ctx)
	if err != nil {
		return nil, err
	}
	return unloads, nil
}

func (s *Service) GetUnloadListByLogin(ctx context.Context, login string) ([]export.Unload, error) {
	unloads, err := s.repo.GetUnloadListByLogin(ctx, login)
	if err != nil {
		return nil, err
	}
	return unloads, nil
}
