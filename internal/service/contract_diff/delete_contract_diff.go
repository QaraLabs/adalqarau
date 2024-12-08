package contract_diff

import "context"

func (s *Service) DeleteContractDiff(ctx context.Context, id int64) error {
	if err := s.repo.DeleteContractDiff(ctx, id); err != nil {
		return err
	}
	return nil
}
