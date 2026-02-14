package unload_excel

import (
	"context"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/unload_excel/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

func (i *Implementation) DownloadUnload(
	ctx context.Context,
	req *connect.Request[pb.DownloadUnloadRequest],
) (*connect.Response[pb.DownloadUnloadResponse], error) {
	const op = "DownloadUnload"

	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, human_error.AccessDenied(nil, "Роль 'viewer' не может скачивать выгрузки")
	}

	if req.Msg.GetUnloadId() == 0 {
		logger.Error(ctx, "Missing unload ID in DownloadUnloadRequest")
		return nil, human_error.BadRequest(nil, "ID выгрузки должен быть указан")
	}

	url, err := i.svc.GetDownloadURL(ctx, req.Msg.GetUnloadId())
	if err != nil {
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
