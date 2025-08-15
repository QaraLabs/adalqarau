package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) CancelUnload(
	ctx context.Context,
	req *pb.CancelUnloadRequest,
) (*pb.CancelUnloadResponse, error) {
	if req.GetUnloadId() == 0 {
		logger.Error(ctx, "Missing unload ID in CancelUnloadRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Unload ID must be provided")
	}

	err := i.svc.CancelUnload(ctx, req.GetUnloadId())
	if err != nil {
		logger.Error(ctx, "Failed to cancel unload", logger.WithError(err))
		return nil, status.Errorf(codes.Internal, "Could not cancel unload: %v", err)
	}

	return &pb.CancelUnloadResponse{}, nil
}
