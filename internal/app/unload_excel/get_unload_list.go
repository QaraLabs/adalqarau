package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetUnloadList(
	ctx context.Context,
	req *pb.GetUnloadListRequest,
) (*pb.GetUnloadListResponse, error) {
	if req.GetLogin() == "" {
		logger.Error(ctx, "Missing login in GetUnloadListRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Login must be provided")
	}

	unloads, err := i.svc.GetUnloadListByLogin(ctx, req.GetLogin())
	if err != nil {
		logger.Error(ctx, "Failed to retrieve unload list", logger.WithError(err))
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
