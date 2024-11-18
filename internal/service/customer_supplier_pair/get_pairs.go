package service

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (s *Service) GetPairsBySupplier(ctx context.Context, supplierBIN string) ([]models.CustomerSupplierPair, error) {
	return s.repo.GetPairsBySupplier(ctx, supplierBIN)
}

func (s *Service) GetPairsByCustomer(ctx context.Context, customerBIN string) ([]models.CustomerSupplierPair, error) {
	return s.repo.GetPairsByCustomer(ctx, customerBIN)
}
