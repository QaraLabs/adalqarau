package service

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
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

func (s *Service) GetCommonPairsBySupplier(ctx context.Context, bin string) ([]models.CustomerSupplierPair, error) {
	commonPairs, err := s.repo.GetPairsBySupplier(ctx, bin)
	if err != nil {
		return nil, err
	}
	return commonPairs, nil
}

func (s *Service) GetCommonPairsByCustomer(ctx context.Context, bin string) ([]models.CustomerSupplierPair, error) {
	commonPairs, err := s.repo.GetPairsByCustomer(ctx, bin)
	if err != nil {
		return nil, err
	}
	return commonPairs, nil
}

func (s *Service) GetCommonPairByID(ctx context.Context, id int64) (models.CustomerSupplierPair, error) {
	pair, err := s.repo.GetPairByID(ctx, id)
	if err != nil {
		return models.CustomerSupplierPair{}, err
	}
	return pair, nil
}

func (s *Service) GetAllCommonPairs(ctx context.Context) ([]models.CustomerSupplierPair, error) {
	commonPairs, err := s.repo.GetAllPairs(ctx)
	if err != nil {
		return nil, err
	}
	return commonPairs, nil
}
