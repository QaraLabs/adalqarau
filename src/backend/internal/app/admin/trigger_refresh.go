package admin

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/admin/v1"
	adminrepo "github.com/DACA-Project/daca/src/backend/internal/repository/admin"
	adminsvc "github.com/DACA-Project/daca/src/backend/internal/service/admin"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) TriggerRefresh(
	ctx context.Context,
	req *connect.Request[pb.TriggerRefreshRequest],
) (*connect.Response[pb.TriggerRefreshResponse], error) {
	const op = "TriggerRefresh"

	target := fromProtoRefreshTarget(req.Msg.GetTarget())
	if target == "" {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			adminrepo.ErrUnsupportedRefreshTarget,
			"Неизвестный тип обновления",
			human_error.BadRequest,
		)
	}

	err := i.svc.TriggerRefresh(ctx, target)
	if err != nil {
		humanCode := human_error.Internal
		humanMessage := "Не удалось запустить обновление"

		switch {
		case errors.Is(err, adminrepo.ErrUnsupportedRefreshTarget):
			humanCode = human_error.BadRequest
			humanMessage = "Неизвестный тип обновления"
		case errors.Is(err, adminsvc.ErrRefreshAlreadyRunning):
			humanCode = human_error.Conflict
			humanMessage = "Обновление уже выполняется"
		}

		return nil, human_error.GetHumanErrorOrWrap(op, err, humanMessage, humanCode)
	}

	return connect.NewResponse(&pb.TriggerRefreshResponse{
		Message: "Обновление запущено",
	}), nil
}
