package unload_excel

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/unload_excel"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) DownloadUnload(ctx context.Context, req *pb.DownloadUnloadRequest) (*pb.DownloadUnloadResponse, error) {
	if req.UnloadId == 0 {
		log.Error("Missing unload ID in DownloadUnloadRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Unload ID must be provided")
	}

	url, err := s.svc.GetDownloadURL(ctx, req.UnloadId)
	if err != nil {
		log.WithError(err).Error("Failed to generate download URL")
		return nil, status.Errorf(codes.Internal, "Could not download unload: %v", err)
	}

	return &pb.DownloadUnloadResponse{
		Url: url,
	}, nil
}
