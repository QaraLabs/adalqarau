package service

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) GetCustomerSupplierPairs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplierPair, int, error) {
	customerSupplierPairs, err := s.repo.GetCustomerSupplierPairs(ctx, limit, offset, sortCriteria)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalCustomerSupplierPairsCount(ctx)
	if err != nil {
		return nil, 0, err
	}

	return customerSupplierPairs, int(totalCount), nil
}

func (s *Service) GetCustomerSupplierPairsBySupplier(ctx context.Context, bin string) ([]models.CustomerSupplierPair, error) {
	customerSupplierPairs, err := s.repo.GetPairsBySupplier(ctx, bin)
	if err != nil {
		return nil, err
	}
	return customerSupplierPairs, nil
}

func (s *Service) GetCustomerSupplierPairsByCustomer(ctx context.Context, bin string) ([]models.CustomerSupplierPair, error) {
	customerSupplierPairs, err := s.repo.GetPairsByCustomer(ctx, bin)
	if err != nil {
		return nil, err
	}
	return customerSupplierPairs, nil
}

func (s *Service) GetCustomerSupplierPairByID(ctx context.Context, id int64) (models.CustomerSupplierPair, error) {
	pair, err := s.repo.GetPairByID(ctx, id)
	if err != nil {
		return models.CustomerSupplierPair{}, err
	}
	return pair, nil
}

func (s *Service) GetAllCustomerSupplierPairs(ctx context.Context) ([]models.CustomerSupplierPair, error) {
	customerSupplierPairs, err := s.repo.GetAllPairs(ctx)
	if err != nil {
		return nil, err
	}
	return customerSupplierPairs, nil
}
