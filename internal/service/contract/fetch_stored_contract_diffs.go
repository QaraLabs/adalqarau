package contract

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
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

	return contractDiffs, int(totalCount), nil
}
