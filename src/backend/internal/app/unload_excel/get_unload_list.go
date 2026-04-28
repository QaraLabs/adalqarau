package unload_excel

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (impl *Implementation) GetUnloadList(
	ctx context.Context,
	req *connect.Request[pb.GetUnloadListRequest],
) (*connect.Response[pb.GetUnloadListResponse], error) {
	const op = "GetUnloadList"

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

	reports, err := impl.svc.GetUserCompanyReports(ctx, req.Msg.GetLogin())
	if err != nil {
		logger.Error(ctx, "Failed to retrieve company reports", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить отчеты по компаниям. Попробуйте позже.",
			human_error.Internal,
		)
	}

	var unloadInfos []*pb.UnloadInfo
	for _, unload := range unloads {
		unloadInfos = append(unloadInfos, unload.ToProto())
	}

	return connect.NewResponse(&pb.GetUnloadListResponse{
		Unloads: unloadInfos,
		Reports: reports,
	}), nil
}
