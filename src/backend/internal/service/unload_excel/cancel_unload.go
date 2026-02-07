package unload_excel

import "context"

func (s *Service) CancelUnload(ctx context.Context, unloadID int64) error {
	err := s.repo.CancelUnload(ctx, unloadID)
	if err != nil {
		return err
	}
	return nil
}
