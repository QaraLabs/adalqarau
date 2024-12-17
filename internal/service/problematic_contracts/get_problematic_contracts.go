package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) GetProblematicContracts(ctx context.Context, filter models.GetIndicatorFilter) ([]models.ProblematicContract, int, error) {
	contracts, err := s.repo.GetProblematicContracts(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalProblematicContractsCount(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return contracts, int(totalCount), nil
}
