package customer_supplier_pair

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	"github.com/DACA-Project/daca-api/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Implementation) UpdateCustomerSupplierPair(ctx context.Context, req *pb.UpdateCustomerSupplierPairRequest) (*emptypb.Empty, error) {
	updateRequest := models.GetUpdateRequest(req.Id, models.IndicatorStatus(req.Status), req.Reason)
	if err := s.svc.UpdateCustomerSupplierPair(ctx, updateRequest); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update customer supplier pair: %v", err)
	}

	return &emptypb.Empty{}, nil
}
