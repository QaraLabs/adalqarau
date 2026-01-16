package contract_sum_increase

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_sum_increase/v1"
	"github.com/DACA-Project/daca-api/internal/service/contract_sum_increase"
)

type Implementation struct {
	pb.UnimplementedContractSumIncreaseServiceServer
	svc *contract_sum_increase.Service
}

func NewContractDiffServiceServer(svc *contract_sum_increase.Service) *Implementation {
	return &Implementation{svc: svc}
}
