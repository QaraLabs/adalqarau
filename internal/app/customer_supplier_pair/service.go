package customer_supplier_pair

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	"github.com/DACA-Project/daca-api/internal/models"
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
