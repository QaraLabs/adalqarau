package minimal_dumping

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping/v1"
	minimaldumping "github.com/DACA-Project/daca-api/internal/service/minimal_dumping"
)

type Implementation struct {
	pb.UnimplementedMinimalDumpingServiceServer
	svc *minimaldumping.Service
}

func NewMinimalDumpingContractServiceServer(svc *minimaldumping.Service) *Implementation {
	return &Implementation{svc: svc}
}
