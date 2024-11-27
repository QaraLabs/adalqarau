package service

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository interface {
	GetContractsCount(ctx context.Context) (int, error)
	GetContractDiffCount(ctx context.Context) (int, error)
	GetCustomerSupplierPairsCount(ctx context.Context) (int, error)
	GetProblematicContractsCount(ctx context.Context) (int, error)
}

type Service struct {
	repo Repository
}

func NewMonitoringService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetMonitoringInfo(ctx context.Context) (models.MonitoringInfo, error) {
	var info models.MonitoringInfo

	contractsCount, err := s.repo.GetContractsCount(ctx)
	if err != nil {
		return models.MonitoringInfo{}, err
	}
	info.ContractsCount = contractsCount

	contractDiffCount, err := s.repo.GetContractDiffCount(ctx)
	if err != nil {
		return models.MonitoringInfo{}, err
	}
	info.ContractDiffCount = contractDiffCount

	customerSupplierPairsCount, err := s.repo.GetCustomerSupplierPairsCount(ctx)
	if err != nil {
		return models.MonitoringInfo{}, err
	}
	info.CustomerSupplierPairsCount = customerSupplierPairsCount

	problematicContractsCount, err := s.repo.GetProblematicContractsCount(ctx)
	if err != nil {
		return models.MonitoringInfo{}, err
	}
	info.ProblematicContractsCount = problematicContractsCount

	return info, nil
}
