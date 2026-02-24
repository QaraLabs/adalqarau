package suspicious_contracts

import (
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/suspicious_contracts/v1"
	"github.com/DACA-Project/daca/src/backend/internal/service/suspicious_contracts"
)

type Implementation struct {
	pb.UnimplementedSuspiciousContractsServiceServer
	svc *suspicious_contracts.Service
}

func NewSuspiciousContractsServiceServer(svc *suspicious_contracts.Service) *Implementation {
	return &Implementation{svc: svc}
}
