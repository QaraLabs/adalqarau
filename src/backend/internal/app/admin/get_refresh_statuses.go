package admin

import (
	"context"

	"connectrpc.com/connect"
	"github.com/samber/lo"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/admin/v1"
	"github.com/DACA-Project/daca/src/backend/internal/service/admin"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetRefreshStatuses(
	ctx context.Context,
	_ *connect.Request[pb.GetRefreshStatusesRequest],
) (*connect.Response[pb.GetRefreshStatusesResponse], error) {
	const op = "GetRefreshStatuses"

	statuses, err := i.svc.GetRefreshStatuses(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить статусы обновления",
			human_error.Internal,
		)
	}

	pbStatuses := lo.Map(statuses, func(status admin.RefreshStatus, _ int) *pb.RefreshStatus {
		return &pb.RefreshStatus{
			Target:      toProtoRefreshTarget(status.Target),
			State:       toProtoRefreshState(status.State),
			LastUpdated: toRFC3339(status.LastUpdated),
			StartedAt:   toRFC3339(status.StartedAt),
		}
	})

	return connect.NewResponse(&pb.GetRefreshStatusesResponse{Statuses: pbStatuses}), nil
}
