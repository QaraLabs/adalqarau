package service

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error {
	return s.repo.SaveContractsCustomerSupplierRaw(ctx, contracts)
}
