package super_dumping

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/super_dumping/v1"
	dumping "github.com/DACA-Project/daca-api/internal/service/super_dumping"
)

type Implementation struct {
	pb.UnimplementedSuperDumpingServiceServer
	svc *dumping.Service
}

func NewDumpingContractServiceServer(svc *dumping.Service) *Implementation {
	return &Implementation{svc: svc}
}
