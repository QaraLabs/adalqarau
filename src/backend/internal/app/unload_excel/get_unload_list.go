package unloadexcel

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (impl *Implementation) GetUnloadList(
	ctx context.Context,
	req *connect.Request[pb.GetUnloadListRequest],
) (*connect.Response[pb.GetUnloadListResponse], error) {
	const op = "unload_excel.Implementation.GetUnloadList"

	if req.Msg.GetLogin() == "" {
		logger.Error(ctx, "Missing login in GetUnloadListRequest")
		return nil, human_error.BadRequest(nil, "Логин пользователя должен быть указан")
	}

	unloads, err := impl.svc.GetUnloadListByLogin(ctx, req.Msg.GetLogin())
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

	return connect.NewResponse(&pb.GetUnloadListResponse{
		Unloads: unloadInfos,
	}), nil
}
