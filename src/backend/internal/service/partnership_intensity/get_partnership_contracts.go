package service

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (s *Service) GetPartnershipContracts(
	ctx context.Context,
	customerBIN string,
	supplierBIN string,
	year int32,
	regions []int32,
	limit int32,
	offset int32,
) ([]contract.Contract, int64, error) {
	return s.repo.GetPartnershipContracts(
		ctx,
		customerBIN,
		supplierBIN,
		year,
		regions,
		limit,
		offset,
	)
}
