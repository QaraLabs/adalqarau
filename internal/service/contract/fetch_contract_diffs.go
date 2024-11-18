package contract

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (s *Service) FetchContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error) {
	return s.repo.FetchContractDiffsBySupplier(ctx, supplierBIN)
}

func (s *Service) FetchContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error) {
	return s.repo.FetchContractDiffsByCustomer(ctx, customerBIN)
}
