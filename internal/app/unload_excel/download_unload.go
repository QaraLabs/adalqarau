package unload_excel

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/unload_excel"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) DownloadUnload(
	ctx context.Context,
	req *pb.DownloadUnloadRequest,
) (*pb.DownloadUnloadResponse, error) {
	if req.GetUnloadId() == 0 {
		log.Error().Msg("Missing unload ID in DownloadUnloadRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Unload ID must be provided")
	}

	url, err := s.svc.GetDownloadURL(ctx, req.GetUnloadId())
	if err != nil {
		log.Error().Err(err).Msg("Failed to generate download URL")
		return nil, status.Errorf(codes.Internal, "Could not download unload: %v", err)
	}

	return &pb.DownloadUnloadResponse{
		Url: url,
	}, nil
}
