package customer_supplier_pair

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Implementation) UpdateCustomerSupplierPair(
	ctx context.Context,
	req *pb.UpdateCustomerSupplierPairRequest,
) (*emptypb.Empty, error) {
	ctxInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get context info: %v", err)
	}
	login := ctxInfo.Username
	updateRequest := models.GetUpdateRequest(
		models.IndicatorCustomerSupplierPairs,
		req.GetId(),
		int(req.GetStatus()),
		login,
		time.Now(),
		req.GetReason(),
	)
	if err = s.svc.UpdateCustomerSupplierPair(ctx, updateRequest); err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"Failed to update customer supplier pair: %v",
			err,
		)
	}

	return &emptypb.Empty{}, nil
}
