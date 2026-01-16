package accelerated_payments

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/accelerated_payments/v1"
	problematic "github.com/DACA-Project/daca-api/internal/service/accelerated_payments"
)

type Implementation struct {
	pb.UnimplementedAcceleratedPaymentsServiceServer
	svc *problematic.Service
}

func NewProblematicContractServiceServer(svc *problematic.Service) *Implementation {
	return &Implementation{svc: svc}
}
