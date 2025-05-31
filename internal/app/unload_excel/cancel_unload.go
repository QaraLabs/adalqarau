package unload_excel

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) CancelUnload(
	ctx context.Context,
	req *pb.CancelUnloadRequest,
) (*pb.CancelUnloadResponse, error) {
	if req.GetUnloadId() == 0 {
		log.Error().Msg("Missing unload ID in CancelUnloadRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Unload ID must be provided")
	}

	err := i.svc.CancelUnload(ctx, req.GetUnloadId())
	if err != nil {
		log.Error().Err(err).Msg("Failed to cancel unload")
		return nil, status.Errorf(codes.Internal, "Could not cancel unload: %v", err)
	}

	return &pb.CancelUnloadResponse{}, nil
}
