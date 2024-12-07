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

	customerSupplierPairs, err = s.EnrichCustomerSupplierPairs(ctx, customerSupplierPairs)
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

	return s.EnrichCustomerSupplierPairs(ctx, customerSupplierPairs)
}

func (s *Service) GetCustomerSupplierPairsByCustomer(ctx context.Context, bin string) ([]models.CustomerSupplierPair, error) {
	customerSupplierPairs, err := s.repo.GetPairsByCustomer(ctx, bin)
	if err != nil {
		return nil, err
	}

	return s.EnrichCustomerSupplierPairs(ctx, customerSupplierPairs)
}

func (s *Service) GetCustomerSupplierPairByID(ctx context.Context, id int64) (models.CustomerSupplierPair, error) {
	pair, err := s.repo.GetPairByID(ctx, id)
	if err != nil {
		return models.CustomerSupplierPair{}, err
	}

	enrichedPairs, err := s.EnrichCustomerSupplierPairs(ctx, []models.CustomerSupplierPair{pair})
	if err != nil {
		return models.CustomerSupplierPair{}, err
	}

	return enrichedPairs[0], nil
}

func (s *Service) GetAllCustomerSupplierPairs(ctx context.Context) ([]models.CustomerSupplierPair, error) {
	customerSupplierPairs, err := s.repo.GetAllPairs(ctx)
	if err != nil {
		return nil, err
	}

	return s.EnrichCustomerSupplierPairs(ctx, customerSupplierPairs)
}

func (s *Service) EnrichCustomerSupplierPairs(ctx context.Context, pairs []models.CustomerSupplierPair) ([]models.CustomerSupplierPair, error) {
	supplierBINs := make(map[string]struct{})
	customerBINs := make(map[string]struct{})
	for _, pair := range pairs {
		if pair.SupplierBIN != "" {
			supplierBINs[pair.SupplierBIN] = struct{}{}
		}
		if pair.CustomerBIN != "" {
			customerBINs[pair.CustomerBIN] = struct{}{}
		}
	}

	supplierBINList := make([]string, 0, len(supplierBINs))
	for bin := range supplierBINs {
		supplierBINList = append(supplierBINList, bin)
	}

	customerBINList := make([]string, 0, len(customerBINs))
	for bin := range customerBINs {
		customerBINList = append(customerBINList, bin)
	}

	suppliers, err := s.customerSupplierRepo.GetSuppliersByBINs(ctx, supplierBINList)
	if err != nil {
		return nil, err
	}

	customers, err := s.customerSupplierRepo.GetCustomersByBINs(ctx, customerBINList)
	if err != nil {
		return nil, err
	}

	for i, pair := range pairs {
		if supplier, exists := suppliers[pair.SupplierBIN]; exists {
			pairs[i].Supplier = *supplier
		}
		if customer, exists := customers[pair.CustomerBIN]; exists {
			pairs[i].Customer = *customer
		}
	}

	return pairs, nil
}
