package admin

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) ListCronJobs(
	ctx context.Context,
	_ *connect.Request[pb.ListCronJobsRequest],
) (*connect.Response[pb.ListCronJobsResponse], error) {
	const op = "admin.Implementation.ListCronJobs"
	jobs, err := impl.svc.ListCronJobs(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err, "Не удалось получить cron-задания", human_error.Internal,
		)
	}
	result := make([]*pb.CronJob, len(jobs))
	for idx, job := range jobs {
		result[idx] = &pb.CronJob{
			JobName:   job.JobName,
			Schedule:  job.Schedule,
			Enabled:   job.Enabled,
			NextRunAt: formatOptionalSyncTime(job.NextRunAt),
		}
		if job.LastRun != nil {
			result[idx].LastRun = scheduledRunProto(*job.LastRun)
		}
	}
	return connect.NewResponse(&pb.ListCronJobsResponse{Jobs: result}), nil
}
