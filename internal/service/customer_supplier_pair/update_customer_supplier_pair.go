package service

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) UpdateCustomerSupplierPair(ctx context.Context, req models.UpdateRequest) error {
	return s.repo.UpdateCustomerSupplierPair(ctx, req)
}
