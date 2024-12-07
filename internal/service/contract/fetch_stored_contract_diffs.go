package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ContractDiff, int, error) {
	contractDiffs, err := s.repo.FetchStoredContractDiffs(ctx, limit, offset, sortCriteria)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalContractDiffsCount(ctx)
	if err != nil {
		return nil, 0, err
	}

	contractDiffs, err = s.EnrichContractDiffs(ctx, contractDiffs)
	if err != nil {
		return nil, 0, err
	}

	return contractDiffs, int(totalCount), nil
}

func (s *Service) GetAllContractDiffs(ctx context.Context) ([]models.ContractDiff, error) {
	contractDiffs, err := s.repo.GetAllContractDiffs(ctx)
	if err != nil {
		return nil, err
	}

	contractDiffs, err = s.EnrichContractDiffs(ctx, contractDiffs)
	if err != nil {
		return nil, err
	}

	return contractDiffs, nil
}
