package customer_supplier_pair

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	"github.com/DACA-Project/daca-api/internal/models"
)

type Service interface {
	GetCommonPairs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplierPair, int, error)
	DeleteCustomerSupplierPair(ctx context.Context, id int64) error
	GetCommonPairsBySupplier(ctx context.Context, bin string) ([]models.CustomerSupplierPair, error)
	GetCommonPairsByCustomer(ctx context.Context, bin string) ([]models.CustomerSupplierPair, error)
	GetCommonPairByID(ctx context.Context, id int64) (models.CustomerSupplierPair, error)
	GetAllCommonPairs(ctx context.Context) ([]models.CustomerSupplierPair, error)
}

type Implementation struct {
	pb.UnimplementedCustomerSupplierPairServiceServer
	svc Service
}

func NewCustomerSupplierPairServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
