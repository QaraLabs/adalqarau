package problematic_contracts

import (
	"context"

	pb "github.com/RomanVassilchenko/DACA/internal/api/problematic_contract"
	"github.com/RomanVassilchenko/DACA/internal/models"
)

type Service interface {
	FetchProblematicContracts(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ProblematicContract, int, error)
	DeleteProblematicContract(ctx context.Context, id int64) error
}

type Implementation struct {
	pb.UnimplementedProblematicContractServiceServer
	svc Service
}

func NewProblematicContractServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
