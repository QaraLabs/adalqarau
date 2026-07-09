package admin

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) UpdateIndicatorAccessFlag(
	ctx context.Context,
	req *connect.Request[pb.UpdateIndicatorAccessFlagRequest],
) (*connect.Response[pb.UpdateIndicatorAccessFlagResponse], error) {
	const op = "admin.Implementation.UpdateIndicatorAccessFlag"

	flag, err := impl.svc.UpdateIndicatorAccessFlag(
		ctx,
		req.Msg.GetIndicator(),
		req.Msg.GetEnabled(),
		req.Msg.GetAllowedRoles(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось обновить настройку доступа к индикатору",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.UpdateIndicatorAccessFlagResponse{Flag: flag}), nil
}
