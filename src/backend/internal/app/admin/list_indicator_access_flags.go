package admin

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) ListIndicatorAccessFlags(
	ctx context.Context,
	_ *connect.Request[pb.ListIndicatorAccessFlagsRequest],
) (*connect.Response[pb.ListIndicatorAccessFlagsResponse], error) {
	const op = "admin.Implementation.ListIndicatorAccessFlags"

	flags, err := impl.svc.ListIndicatorAccessFlags(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить настройки доступа к индикаторам",
			human_error.Internal,
		)
	}

	protoFlags := make([]*pb.IndicatorAccessFlag, 0, len(flags))
	for _, flag := range flags {
		protoFlags = append(protoFlags, indicatorAccessFlagToProto(flag))
	}
	return connect.NewResponse(&pb.ListIndicatorAccessFlagsResponse{Flags: protoFlags}), nil
}
