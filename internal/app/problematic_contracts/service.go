package problematic_contracts

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	problematic "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
)

type Implementation struct {
	pb.UnimplementedProblematicContractsServiceServer
	svc *problematic.Service
}

func NewProblematicContractServiceServer(svc *problematic.Service) *Implementation {
	return &Implementation{svc: svc}
}
