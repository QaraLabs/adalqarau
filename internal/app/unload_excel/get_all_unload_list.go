package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
)

func (i *Implementation) GetAllUnloadList(
	ctx context.Context,
	_ *pb.GetAllUnloadListRequest,
) (*pb.GetAllUnloadListResponse, error) {
	const op = "GetAllUnloadList"

	unloads, err := i.svc.GetUnloadList(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to retrieve unload list", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список всех выгрузок. Попробуйте позже.",
			human_error.Internal,
		)
	}

	var unloadInfos []*pb.UnloadInfo
	for _, unload := range unloads {
		unloadInfos = append(unloadInfos, unload.ToProto())
	}

	return &pb.GetAllUnloadListResponse{
		Unloads: unloadInfos,
	}, nil
}
