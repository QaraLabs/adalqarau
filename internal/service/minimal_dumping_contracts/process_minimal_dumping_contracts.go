package minimal_dumping_contracts

import "context"

func (s *Service) ProcessMinimalDumpingContracts(ctx context.Context) error {
	err := s.repo.ProcessMinimalDumpingContracts(ctx, s.threshold)
	return err
}
