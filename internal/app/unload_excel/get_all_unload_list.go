package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetAllUnloadList(
	ctx context.Context,
	_ *pb.GetAllUnloadListRequest,
) (*pb.GetAllUnloadListResponse, error) {
	unloads, err := i.svc.GetUnloadList(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to retrieve unload list", logger.WithError(err))
		return nil, status.Errorf(codes.Internal, "Could not fetch unload list: %v", err)
	}

	var unloadInfos []*pb.UnloadInfo
	for _, unload := range unloads {
		unloadInfos = append(unloadInfos, unload.ToProto())
	}

	return &pb.GetAllUnloadListResponse{
		Unloads: unloadInfos,
	}, nil
}
