package service

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (s *Service) SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error {
	return s.repo.SaveContractsCustomerSupplierRaw(ctx, contracts)
}
