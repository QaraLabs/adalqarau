package admin

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (i *Implementation) DeleteUnload(
	ctx context.Context,
	req *connect.Request[pb.DeleteUnloadRequest],
) (*connect.Response[pb.DeleteUnloadResponse], error) {
	const op = "DeleteUnload"

	err := i.svc.DeleteUnload(ctx, req.Msg.GetId())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось удалить выгрузку",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.DeleteUnloadResponse{
		Message: "Выгрузка успешно удалена",
	}), nil
}
