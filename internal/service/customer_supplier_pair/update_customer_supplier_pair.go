package service

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) UpdateCustomerSupplierPair(ctx context.Context, req models.UpdateRequest) error {
	if err := s.repo.UpdateCustomerSupplierPair(ctx, req); err != nil {
		return err
	}

	if err := s.telegramService.NotifyCloseIndicator(ctx, req); err != nil {
		return err
	}

	return nil
}
