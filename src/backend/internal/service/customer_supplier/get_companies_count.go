package customersupplier

import (
	"context"
	"fmt"
)

func (s *Service) GetCompaniesCount(ctx context.Context) (int64, error) {
	count, err := s.repository.Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("get companies count: %w", err)
	}
	return count, nil
}
