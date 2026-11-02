package admin

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
)

func (impl *Handler) ListCronJobs(
	ctx context.Context,
	_ *connect.Request[pb.ListCronJobsRequest],
) (*connect.Response[pb.ListCronJobsResponse], error) {
	jobs, err := impl.svc.ListCronJobs(ctx)
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonCronJobsListFailed, apperror.Internal)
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
