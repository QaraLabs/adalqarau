package problematic_contracts

import "context"

func (s *Service) DeleteProblematicContract(ctx context.Context, id int64) error {
	return s.repo.DeleteProblematicContract(ctx, id)
}
