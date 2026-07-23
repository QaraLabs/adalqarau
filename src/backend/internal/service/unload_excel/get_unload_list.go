package unloadexcel

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) GetUnloadList(ctx context.Context, scope export.AccessScope) ([]export.Unload, error) {
	const op = "unload_excel.Service.GetUnloadList"

	unloads, err := s.repo.GetUnloadList(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return unloads, nil
}

func (s *Service) GetUnloadListByLogin(ctx context.Context, login string, scope export.AccessScope) ([]export.Unload, error) {
	const op = "unload_excel.Service.GetUnloadListByLogin"

	unloads, err := s.repo.GetUnloadListByLogin(ctx, login, scope)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return unloads, nil
}
