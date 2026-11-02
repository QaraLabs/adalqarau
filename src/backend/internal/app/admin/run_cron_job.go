package admin

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
)

func (impl *Implementation) RunCronJob(
	ctx context.Context,
	req *connect.Request[pb.RunCronJobRequest],
) (*connect.Response[pb.RunCronJobResponse], error) {
	const op = "admin.Implementation.RunCronJob"
	run, err := impl.svc.RunCronJob(ctx, req.Msg.GetJobName())
	if err != nil {
		return nil, apperror.Wrap(
			op, err, apperror.ReasonCronJobRunFailed, apperror.Internal,
		)
	}
	return connect.NewResponse(&pb.RunCronJobResponse{Run: scheduledRunProto(run)}), nil
}
