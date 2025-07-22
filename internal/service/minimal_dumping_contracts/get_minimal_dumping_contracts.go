package minimal_dumping_contracts

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) GetMinimalDumpingContracts(
	ctx context.Context,
	filter models.GetIndicatorFilter,
) ([]models.MinimalDumpingContract, int, error) {
	contracts, err := s.repo.GetMinimalDumpingContracts(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get minimal dumping contracts: %w", err)
	}

	totalCount, err := s.repo.GetTotalMinimalDumpingContractsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total count: %w", err)
	}

	return contracts, int(totalCount), nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	years, err := s.repo.GetAvailableYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get available years: %w", err)
	}
	return years, nil
}

func (s *Service) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	methods, err := s.repo.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get available fakt trade methods: %w", err)
	}
	return methods, nil
}
