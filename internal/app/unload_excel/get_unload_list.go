package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
)

func (i *Implementation) GetUnloadList(
	ctx context.Context,
	req *pb.GetUnloadListRequest,
) (*pb.GetUnloadListResponse, error) {
	const op = "GetUnloadList"

	if req.GetLogin() == "" {
		logger.Error(ctx, "Missing login in GetUnloadListRequest")
		return nil, human_error.BadRequest(nil, "Логин пользователя должен быть указан")
	}

	unloads, err := i.svc.GetUnloadListByLogin(ctx, req.GetLogin())
	if err != nil {
		logger.Error(ctx, "Failed to retrieve unload list", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список выгрузок. Попробуйте позже.",
			human_error.Internal,
		)
	}

	var unloadInfos []*pb.UnloadInfo
	for _, unload := range unloads {
		unloadInfos = append(unloadInfos, unload.ToProto())
	}

	return &pb.GetUnloadListResponse{
		Unloads: unloadInfos,
	}, nil
}
