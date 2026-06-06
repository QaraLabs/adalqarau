package unload_excel

import (
	"context"
	"fmt"
)

func (s *Service) CancelUnload(ctx context.Context, unloadID int64) error {
	const op = "unload_excel.Service.CancelUnload"

	err := s.repo.CancelUnload(ctx, unloadID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
