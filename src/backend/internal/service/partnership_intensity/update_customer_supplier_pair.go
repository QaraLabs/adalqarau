package service

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateCustomerSupplierPair(ctx context.Context, req common.UpdateRequest) error {
	const op = "service.Service.UpdateCustomerSupplierPair"

	if err := s.repo.UpdateCustomerSupplierPair(ctx, req); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	s.cache.InvalidateIndicator(ctx, "partnership_intensity")

	if err := s.telegramService.NotifyCloseIndicator(ctx, req); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
