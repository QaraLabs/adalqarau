package unloadexcel

import (
	"context"
	"time"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (impl *Implementation) GetAllUnloadList(
	ctx context.Context,
	_ *connect.Request[pb.GetAllUnloadListRequest],
) (*connect.Response[pb.GetAllUnloadListResponse], error) {
	const op = "unload_excel.Implementation.GetAllUnloadList"

	scope, err := unloadAccessScope(ctx, true)
	if err != nil {
		return nil, human_error.Unauthorized(err, "Не удалось определить пользователя")
	}
	if !scope.AdminOverride {
		return nil, human_error.AccessDenied(nil, "Метод доступен только администраторам")
	}

	unloads, err := impl.svc.GetUnloadList(ctx, scope)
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
	now := time.Now()
	for _, unload := range unloads {
		unloadInfos = append(unloadInfos, unloadToProto(unload, now))
	}

	return connect.NewResponse(&pb.GetAllUnloadListResponse{
		Unloads: unloadInfos,
	}), nil
}
