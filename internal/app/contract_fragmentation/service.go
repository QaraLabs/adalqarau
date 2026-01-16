package contract_fragmentation

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_fragmentation/v1"
	contractfragmentation "github.com/DACA-Project/daca-api/internal/service/contract_fragmentation"
)

type Implementation struct {
	pb.UnimplementedContractFragmentationServiceServer
	svc *contractfragmentation.Service
}

func NewContractFragmentationServiceServer(svc *contractfragmentation.Service) *Implementation {
	return &Implementation{svc: svc}
}
