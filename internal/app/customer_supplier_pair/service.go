package customer_supplier_pair

import (
	"context"

	pb "github.com/RomanVassilchenko/DACA/internal/api/customer_supplier_pair"
	"github.com/RomanVassilchenko/DACA/internal/models"
)

type Service interface {
	GetCommonPairs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplierPair, int, error)
	DeleteCustomerSupplierPair(ctx context.Context, id int64) error
}

type Implementation struct {
	pb.UnimplementedCustomerSupplierPairServiceServer
	svc Service
}

func NewCustomerSupplierPairServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
