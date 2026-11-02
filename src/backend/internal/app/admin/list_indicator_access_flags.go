package admin

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
)

func (impl *Implementation) ListIndicatorAccessFlags(
	ctx context.Context,
	_ *connect.Request[pb.ListIndicatorAccessFlagsRequest],
) (*connect.Response[pb.ListIndicatorAccessFlagsResponse], error) {
	const op = "admin.Implementation.ListIndicatorAccessFlags"

	flags, err := impl.svc.ListIndicatorAccessFlags(ctx)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonIndicatorAccessFlagsListFailed,
			apperror.Internal,
		)
	}

	protoFlags := make([]*pb.IndicatorAccessFlag, 0, len(flags))
	for _, flag := range flags {
		protoFlags = append(protoFlags, indicatorAccessFlagToProto(flag))
	}
	return connect.NewResponse(&pb.ListIndicatorAccessFlagsResponse{Flags: protoFlags}), nil
}
