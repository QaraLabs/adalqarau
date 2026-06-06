package unload_excel

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) GetUnloadList(ctx context.Context) ([]export.Unload, error) {
	const op = "unload_excel.Service.GetUnloadList"

	unloads, err := s.repo.GetUnloadList(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return unloads, nil
}

func (s *Service) GetUnloadListByLogin(ctx context.Context, login string) ([]export.Unload, error) {
	const op = "unload_excel.Service.GetUnloadListByLogin"

	unloads, err := s.repo.GetUnloadListByLogin(ctx, login)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return unloads, nil
}
