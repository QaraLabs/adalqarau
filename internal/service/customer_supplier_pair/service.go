package service

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	ProcessContractsForPairs(ctx context.Context) error
	GetCustomerSupplierPairs(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) ([]models.CustomerSupplierPair, error)
	GetTotalCustomerSupplierPairsCount(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) (int64, error)
	UpdateCustomerSupplierPair(ctx context.Context, updateRequest models.UpdateRequest) error
}

type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*models.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*models.Company, error)
}

type TelegramService interface {
	NotifyCloseIndicator(ctx context.Context, updateReq models.UpdateRequest) error
}

type Service struct {
	repo                 Repository
	customerSupplierRepo CustomerSupplierRepository
	telegramService      TelegramService
}

func NewCustomerSupplierPairService(
	repo Repository,
	customerSupplierRepo CustomerSupplierRepository,
	telegramService TelegramService,
) *Service {
	return &Service{
		repo:                 repo,
		customerSupplierRepo: customerSupplierRepo,
		telegramService:      telegramService,
	}
}
