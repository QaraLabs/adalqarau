package customer_supplier_pair

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	"github.com/DACA-Project/daca-api/internal/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) UpdateCustomerSupplierPair(
	ctx context.Context,
	req *pb.UpdateCustomerSupplierPairRequest,
) (*pb.UpdateCustomerSupplierPairResponse, error) {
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
	if err = i.svc.UpdateCustomerSupplierPair(ctx, updateRequest); err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"Failed to update customer supplier pair: %v",
			err,
		)
	}

	return &pb.UpdateCustomerSupplierPairResponse{}, nil
}
