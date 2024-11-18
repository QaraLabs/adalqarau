package service

import "context"

func (s *Service) ProcessContractsForPairs(ctx context.Context) error {
	return s.repo.ProcessContractsForPairs(ctx)
}
