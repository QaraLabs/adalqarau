package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) FetchProblematicContracts(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ProblematicContract, int, error) {
	contracts, err := s.repo.FetchProblematicContracts(ctx, limit, offset, sortCriteria)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalProblematicContractsCount(ctx)
	if err != nil {
		return nil, 0, err
	}

	return contracts, int(totalCount), nil
}

func (s *Service) FetchProblematicContractsBySupplier(ctx context.Context, supplierBIN string) ([]models.ProblematicContract, error) {
	return s.repo.FetchProblematicContractsBySupplier(ctx, supplierBIN)
}

func (s *Service) FetchProblematicContractsByCustomer(ctx context.Context, customerBIN string) ([]models.ProblematicContract, error) {
	return s.repo.FetchProblematicContractsByCustomer(ctx, customerBIN)
}

func (s *Service) FetchProblematicContractByID(ctx context.Context, id int64) (models.ProblematicContract, error) {
	return s.repo.FetchProblematicContractByID(ctx, id)
}

func (s *Service) GetAllProblematicContracts(ctx context.Context) ([]models.ProblematicContract, error) {
	return s.repo.GetAllProblematicContracts(ctx)
}
