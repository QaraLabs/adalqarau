package unload_excel

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) DownloadUnload(
	ctx context.Context,
	req *pb.DownloadUnloadRequest,
) (*pb.DownloadUnloadResponse, error) {
	if req.GetUnloadId() == 0 {
		log.Error().Msg("Missing unload ID in DownloadUnloadRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Unload ID must be provided")
	}

	url, err := i.svc.GetDownloadURL(ctx, req.GetUnloadId())
	if err != nil {
		log.Error().Err(err).Msg("Failed to generate download URL")
		return nil, status.Errorf(codes.Internal, "Could not download unload: %v", err)
	}

	return &pb.DownloadUnloadResponse{
		Url: url,
	}, nil
}
