package partnership_intensity

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/partnership_intensity/v1"
	pair "github.com/DACA-Project/daca-api/internal/service/partnership_intensity"
)

type Implementation struct {
	pb.UnimplementedPartnershipIntensityServiceServer
	svc *pair.Service
}

func NewCustomerSupplierPairServiceServer(svc *pair.Service) *Implementation {
	return &Implementation{svc: svc}
}
