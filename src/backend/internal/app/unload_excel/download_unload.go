package unloadexcel

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (impl *Implementation) DownloadUnload(
	ctx context.Context,
	req *connect.Request[pb.DownloadUnloadRequest],
) (*connect.Response[pb.DownloadUnloadResponse], error) {
	const op = "unload_excel.Implementation.DownloadUnload"

	if err := handlers.EnsureNotViewer(
		ctx,
		"Роль 'viewer' не может скачивать выгрузки",
	); err != nil {
		return nil, err
	}

	if req.Msg.GetUnloadId() == 0 {
		logger.Error(ctx, "Missing unload ID in DownloadUnloadRequest")
		return nil, human_error.BadRequest(nil, "ID выгрузки должен быть указан")
	}

	scope, err := unloadAccessScope(ctx, true)
	if err != nil {
		return nil, human_error.Unauthorized(err, "Не удалось определить пользователя")
	}

	url, err := impl.svc.GetDownloadURL(ctx, req.Msg.GetUnloadId(), scope)
	if err != nil {
		if errors.Is(err, export.ErrUnloadNotFound) {
			return nil, human_error.NotFound(err, "Выгрузка не найдена")
		}
		logger.Error(ctx, "Failed to generate download URL", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось создать ссылку для скачивания. Попробуйте позже.",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.DownloadUnloadResponse{
		Url: url,
	}), nil
}
