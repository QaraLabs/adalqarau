package contract

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (s *Service) GetContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error) {
	diffs, err := s.repo.GetContractDiffsBySupplier(ctx, supplierBIN)
	if err != nil {
		return nil, err
	}
	return diffs, nil
}
