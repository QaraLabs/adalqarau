package unload_excel

import "context"

func (s *Service) CancelUnload(ctx context.Context, unloadId int64) error {
	err := s.repo.CancelUnload(ctx, unloadId)
	if err != nil {
		return err
	}
	return nil
}
