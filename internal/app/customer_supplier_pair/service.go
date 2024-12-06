package customer_supplier_pair

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	"github.com/DACA-Project/daca-api/internal/models"
)

type Service interface {
	GetCustomerSupplierPairs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplierPair, int, error)
	DeleteCustomerSupplierPair(ctx context.Context, id int64) error
	GetCustomerSupplierPairsBySupplier(ctx context.Context, bin string) ([]models.CustomerSupplierPair, error)
	GetCustomerSupplierPairsByCustomer(ctx context.Context, bin string) ([]models.CustomerSupplierPair, error)
	GetCustomerSupplierPairByID(ctx context.Context, id int64) (models.CustomerSupplierPair, error)
	GetAllCustomerSupplierPairs(ctx context.Context) ([]models.CustomerSupplierPair, error)
}

type Implementation struct {
	pb.UnimplementedCustomerSupplierPairServiceServer
	svc Service
}

func NewCustomerSupplierPairServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
