package customer_supplier_pair

import (
	"context"

	pb "github.com/RomanVassilchenko/DACA/internal/api/customer_supplier_pair"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) DeleteCustomerSupplierPair(ctx context.Context, req *pb.DeleteCustomerSupplierPairRequest) (*pb.DeleteCustomerSupplierPairResponse, error) {
	if err := s.svc.DeleteCustomerSupplierPair(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to delete customer-supplier pair")
	}

	return &pb.DeleteCustomerSupplierPairResponse{
		Message: "Customer-supplier pair deleted successfully",
	}, nil
}
