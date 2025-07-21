package unload_excel

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetUnloadList(
	ctx context.Context,
	req *pb.GetUnloadListRequest,
) (*pb.GetUnloadListResponse, error) {
	if req.GetLogin() == "" {
		log.Error().Msg("Missing login in GetUnloadListRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Login must be provided")
	}

	unloads, err := i.svc.GetUnloadListByLogin(ctx, req.GetLogin())
	if err != nil {
		log.Error().Err(err).Msg("Failed to retrieve unload list")
		return nil, status.Errorf(codes.Internal, "Could not fetch unload list: %v", err)
	}

	var unloadInfos []*pb.UnloadInfo
	for _, unload := range unloads {
		unloadInfos = append(unloadInfos, unload.ToProto())
	}

	return &pb.GetUnloadListResponse{
		Unloads: unloadInfos,
	}, nil
}
