package admin

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) RunCronJob(
	ctx context.Context,
	req *connect.Request[pb.RunCronJobRequest],
) (*connect.Response[pb.RunCronJobResponse], error) {
	const op = "admin.Implementation.RunCronJob"
	run, err := impl.svc.RunCronJob(ctx, req.Msg.GetJobName())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err, "Не удалось запустить cron-задание", human_error.Internal,
		)
	}
	return connect.NewResponse(&pb.RunCronJobResponse{Run: scheduledRunProto(run)}), nil
}
