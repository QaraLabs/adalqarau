package problematic_contracts

import "context"

func (s *Service) ProcessProblematicContracts(ctx context.Context) error {
	contracts, err := s.repo.FetchContracts(ctx)
	if err != nil {
		return err
	}

	for _, contract := range contracts {
		err := s.repo.ProcessProblematicContracts(ctx, contract)
		if err != nil {
			return err
		}
	}

	return nil
}
