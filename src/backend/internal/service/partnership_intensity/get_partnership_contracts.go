package service

import (
	"context"
	"fmt"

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
	const op = "service.Service.GetPartnershipContracts"

	contracts, total, err := s.repo.GetPartnershipContracts(
		ctx,
		customerBIN,
		supplierBIN,
		year,
		regions,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return contracts, total, nil
}
