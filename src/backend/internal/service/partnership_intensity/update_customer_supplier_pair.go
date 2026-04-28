package service

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (s *Service) UpdateCustomerSupplierPair(ctx context.Context, req common.UpdateRequest) error {
	if err := s.repo.UpdateCustomerSupplierPair(ctx, req); err != nil {
		return err
	}

	s.cache.InvalidateIndicator(ctx, "partnership_intensity")

	if err := s.telegramService.NotifyCloseIndicator(ctx, req); err != nil {
		return err
	}

	return nil
}
