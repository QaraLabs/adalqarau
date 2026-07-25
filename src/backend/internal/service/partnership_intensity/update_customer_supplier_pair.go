package service

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateCustomerSupplierPair(ctx context.Context, req common.UpdateRequest) error {
	const op = "service.Service.UpdateCustomerSupplierPair"
	if err := s.repository.Update(ctx, req); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if s.cache != nil {
		s.cache.InvalidateIndicator(ctx, "partnership_intensity")
	}
	if s.telegramService == nil {
		return nil
	}
	if err := s.telegramService.NotifyCloseIndicator(ctx, req); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
