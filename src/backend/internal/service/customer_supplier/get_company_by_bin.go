package customersupplier

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

func (s *Service) GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error) {
	if bin == "" {
		return &company.Company{}, nil
	}
	value, err := s.repository.GetByBIN(ctx, bin)
	if err != nil {
		return nil, fmt.Errorf("get company by BIN %q: %w", bin, err)
	}
	if value == nil {
		return &company.Company{}, nil
	}
	return value, nil
}
