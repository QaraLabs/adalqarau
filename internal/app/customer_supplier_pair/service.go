package customer_supplier_pair

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
)

type Service interface {
	GetCustomerSupplierPairs(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) ([]models.CustomerSupplierPair, int, error)
	UpdateCustomerSupplierPair(ctx context.Context, req models.UpdateRequest) error
}

type Implementation struct {
	pb.UnimplementedCustomerSupplierPairServiceServer
	svc Service
}

func NewCustomerSupplierPairServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
