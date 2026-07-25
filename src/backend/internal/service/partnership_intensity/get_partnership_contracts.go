package service

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (s *Service) GetPartnershipContracts(ctx context.Context, customerBIN, supplierBIN string, year int32, regions []int32, limit, offset int32) ([]contract.Contract, int64, error) {
	return s.repository.GetPartnershipContracts(ctx, customerBIN, supplierBIN, year, regions, limit, offset)
}
