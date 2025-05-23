package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) GetContracts(
	ctx context.Context,
	filter models.GetIndicatorFilter,
) ([]models.Contract, int, error) {
	contracts, total, err := s.repo.GetContracts(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return contracts, total, nil
}

func (s *Service) GetContractPayments(ctx context.Context) ([]models.ContractPayment, int, error) {
	payments, total, err := s.repo.GetContractPayments(ctx)
	if err != nil {
		return nil, 0, err
	}

	return payments, total, nil
}
