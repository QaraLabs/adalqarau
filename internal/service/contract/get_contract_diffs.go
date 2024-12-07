package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) GetContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error) {
	diffs, err := s.repo.GetContractDiffsByCustomer(ctx, customerBIN)
	if err != nil {
		return nil, err
	}

	diffs, err = s.EnrichContractDiffs(ctx, diffs)
	if err != nil {
		return nil, err
	}

	return diffs, nil
}

func (s *Service) GetContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error) {
	diffs, err := s.repo.GetContractDiffsBySupplier(ctx, supplierBIN)
	if err != nil {
		return nil, err
	}

	diffs, err = s.EnrichContractDiffs(ctx, diffs)
	if err != nil {
		return nil, err
	}

	return diffs, nil
}
