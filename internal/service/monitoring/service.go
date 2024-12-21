package service

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository interface {
	SaveMonitoringInfo(ctx context.Context, info models.MonitoringInfo) error
	GetLatestMonitoringInfo(ctx context.Context) (models.MonitoringInfo, error)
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
	MonitoringInfo, err := s.repo.GetLatestMonitoringInfo(ctx)
	if err != nil {
		return models.MonitoringInfo{}, err
	}
	return MonitoringInfo, nil
}

func (s *Service) ProcessMonitoringInfo(ctx context.Context) error {
	var info models.MonitoringInfo

	contractsCount, err := s.repo.GetContractsCount(ctx)
	if err != nil {
		return err
	}
	info.ContractsCount = contractsCount

	contractDiffCount, err := s.repo.GetContractDiffCount(ctx)
	if err != nil {
		return err
	}
	info.ContractDiffCount = contractDiffCount

	customerSupplierPairsCount, err := s.repo.GetCustomerSupplierPairsCount(ctx)
	if err != nil {
		return err
	}
	info.CustomerSupplierPairsCount = customerSupplierPairsCount

	problematicContractsCount, err := s.repo.GetProblematicContractsCount(ctx)
	if err != nil {
		return err
	}
	info.ProblematicContractsCount = problematicContractsCount

	info.CalculatedAt = time.Now()

	return s.repo.SaveMonitoringInfo(ctx, info)
}
