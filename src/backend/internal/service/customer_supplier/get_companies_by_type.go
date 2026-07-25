package customersupplier

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

func (s *Service) GetCompaniesByType(ctx context.Context, isCustomer, isSupplier bool) ([]company.Company, error) {
	if !isCustomer && !isSupplier {
		return nil, nil
	}
	companies, err := s.repository.ListByType(ctx, isCustomer, isSupplier)
	if err != nil {
		return nil, fmt.Errorf("get companies by type: %w", err)
	}
	return companies, nil
}
