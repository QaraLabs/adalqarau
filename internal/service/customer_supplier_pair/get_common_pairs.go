package service

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (s *Service) GetCommonPairs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplierPair, int, error) {
	commonPairs, err := s.repo.GetCommonPairs(ctx, limit, offset, sortCriteria)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalCommonPairsCount(ctx)
	if err != nil {
		return nil, 0, err
	}

	return commonPairs, int(totalCount), nil
}
