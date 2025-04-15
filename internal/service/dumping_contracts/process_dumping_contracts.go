package dumping_contracts

import "context"

func (s *Service) ProcessDumpingContracts(ctx context.Context) error {
	err := s.repo.ProcessDumpingContracts(ctx, s.threshold)
	return err
}
