package contract

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) GetContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]contract.Contract, int, error) {
	const op = "contract.Service.GetContracts"

	contracts, total, err := s.repo.GetContracts(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return contracts, total, nil
}

func (s *Service) GetContractPayments(
	ctx context.Context,
) ([]contract.Payment, int, error) {
	const op = "contract.Service.GetContractPayments"

	payments, total, err := s.repo.GetContractPayments(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return payments, total, nil
}
