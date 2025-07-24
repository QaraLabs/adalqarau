package contract_diff

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
)

type Implementation struct {
	pb.UnimplementedContractDiffServiceServer
	svc *contract_diff.Service
}

func NewContractDiffServiceServer(svc *contract_diff.Service) *Implementation {
	return &Implementation{svc: svc}
}
