package minimal_dumping_contracts

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	minimal_dumping "github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
)

type Implementation struct {
	pb.UnimplementedMinimalDumpingContractsServiceServer
	svc *minimal_dumping.Service
}

func NewMinimalDumpingContractServiceServer(svc *minimal_dumping.Service) *Implementation {
	return &Implementation{svc: svc}
}
