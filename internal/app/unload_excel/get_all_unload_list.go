package unload_excel

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetAllUnloadList(
	ctx context.Context,
	_ *pb.GetAllUnloadListRequest,
) (*pb.GetAllUnloadListResponse, error) {
	unloads, err := i.svc.GetUnloadList(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to retrieve unload list")
		return nil, status.Errorf(codes.Internal, "Could not fetch unload list: %v", err)
	}

	var unloadInfos []*pb.UnloadInfo
	for _, unload := range unloads {
		unloadInfos = append(unloadInfos, mapUnloadToProto(unload))
	}

	return &pb.GetAllUnloadListResponse{
		Unloads: unloadInfos,
	}, nil
}
