package minimal_dumping_contracts

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	minimaldumping "github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
)

type Implementation struct {
	pb.UnimplementedMinimalDumpingContractsServiceServer
	svc *minimaldumping.Service
}

func NewMinimalDumpingContractServiceServer(svc *minimaldumping.Service) *Implementation {
	return &Implementation{svc: svc}
}
