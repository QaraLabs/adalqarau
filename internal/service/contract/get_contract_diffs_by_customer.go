package contract

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (s *Service) GetContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error) {
	diffs, err := s.repo.GetContractDiffsByCustomer(ctx, customerBIN)
	if err != nil {
		return nil, err
	}
	return diffs, nil
}
