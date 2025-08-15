package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) DownloadUnload(
	ctx context.Context,
	req *pb.DownloadUnloadRequest,
) (*pb.DownloadUnloadResponse, error) {
	if req.GetUnloadId() == 0 {
		logger.Error(ctx, "Missing unload ID in DownloadUnloadRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Unload ID must be provided")
	}

	url, err := i.svc.GetDownloadURL(ctx, req.GetUnloadId())
	if err != nil {
		logger.Error(ctx, "Failed to generate download URL", logger.WithError(err))
		return nil, status.Errorf(codes.Internal, "Could not download unload: %v", err)
	}

	return &pb.DownloadUnloadResponse{
		Url: url,
	}, nil
}
