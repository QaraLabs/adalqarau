package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	"github.com/DACA-Project/daca-api/internal/models"
)

type Service interface {
	FetchProblematicContracts(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ProblematicContract, int, error)
	DeleteProblematicContract(ctx context.Context, id int64) error
	FetchProblematicContractsBySupplier(ctx context.Context, supplierBIN string) ([]models.ProblematicContract, error)
	FetchProblematicContractsByCustomer(ctx context.Context, customerBIN string) ([]models.ProblematicContract, error)
	FetchProblematicContractByID(ctx context.Context, id int64) (models.ProblematicContract, error)
	GetAllProblematicContracts(ctx context.Context) ([]models.ProblematicContract, error)
}

type Implementation struct {
	pb.UnimplementedProblematicContractServiceServer
	svc Service
}

func NewProblematicContractServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
