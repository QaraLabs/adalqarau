package dumping_contracts

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	dumping "github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
)

type Implementation struct {
	pb.UnimplementedDumpingContractsServiceServer
	svc *dumping.Service
}

func NewDumpingContractServiceServer(svc *dumping.Service) *Implementation {
	return &Implementation{svc: svc}
}
