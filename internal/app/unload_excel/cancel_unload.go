package unload_excel

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/unload_excel"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) CancelUnload(ctx context.Context, req *pb.CancelUnloadRequest) (*pb.CancelUnloadResponse, error) {
	if req.UnloadId == 0 {
		log.Error("Missing unload ID in CancelUnloadRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Unload ID must be provided")
	}

	err := s.svc.CancelUnload(ctx, req.UnloadId)
	if err != nil {
		log.WithError(err).Error("Failed to cancel unload")
		return nil, status.Errorf(codes.Internal, "Could not cancel unload: %v", err)
	}

	return &pb.CancelUnloadResponse{}, nil
}
