package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository interface {
	FetchContracts(ctx context.Context) ([]models.ProblematicContract, error)
	InsertProblematicContract(ctx context.Context, contract models.ProblematicContract) error
	FetchProblematicContracts(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ProblematicContract, error)
	GetTotalProblematicContractsCount(ctx context.Context) (int64, error)
	DeleteProblematicContract(ctx context.Context, id int64) error
	FetchProblematicContractsBySupplier(ctx context.Context, supplierBIN string) ([]models.ProblematicContract, error)
	FetchProblematicContractsByCustomer(ctx context.Context, customerBIN string) ([]models.ProblematicContract, error)
	FetchProblematicContractByID(ctx context.Context, id int64) (models.ProblematicContract, error)
	GetAllProblematicContracts(ctx context.Context) ([]models.ProblematicContract, error)
}

type Service struct {
	repo Repository
}

func NewProblematicContractService(repo Repository) *Service {
	return &Service{repo: repo}
}
