package customer_supplier_pair

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	pair "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
)

type Implementation struct {
	pb.UnimplementedCustomerSupplierPairServiceServer
	svc *pair.Service
}

func NewCustomerSupplierPairServiceServer(svc *pair.Service) *Implementation {
	return &Implementation{svc: svc}
}
