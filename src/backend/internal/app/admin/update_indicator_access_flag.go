package admin

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
)

func (impl *Implementation) UpdateIndicatorAccessFlag(
	ctx context.Context,
	req *connect.Request[pb.UpdateIndicatorAccessFlagRequest],
) (*connect.Response[pb.UpdateIndicatorAccessFlagResponse], error) {
	const op = "admin.Implementation.UpdateIndicatorAccessFlag"

	flag, err := impl.svc.UpdateIndicatorAccessFlag(
		ctx,
		indicatorFromProto(req.Msg.GetIndicator()),
		req.Msg.GetEnabled(),
		userRolesFromProto(req.Msg.GetAllowedRoles()),
	)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonIndicatorAccessFlagUpdateFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.UpdateIndicatorAccessFlagResponse{
		Flag: indicatorAccessFlagToProto(flag),
	}), nil
}
