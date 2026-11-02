package exports

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) GetUnloadList(ctx context.Context, scope export.AccessScope) ([]export.Unload, error) {
	unloads, err := s.repo.GetUnloadList(ctx, scope)
	if err != nil {
		return nil, err
	}
	return unloads, nil
}

func (s *Service) GetUnloadListByLogin(ctx context.Context, login string, scope export.AccessScope) ([]export.Unload, error) {
	unloads, err := s.repo.GetUnloadListByLogin(ctx, login, scope)
	if err != nil {
		return nil, err
	}
	return unloads, nil
}
