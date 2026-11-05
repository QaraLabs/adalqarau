package admin

import (
	"context"
	"time"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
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
			NextRunAt: formatOptionalTime(job.NextRunAt),
		}
		if job.LastRun != nil {
			result[idx].LastRun = scheduledRunProto(*job.LastRun)
		}
	}
	return connect.NewResponse(&pb.ListCronJobsResponse{Jobs: result}), nil
}

func (impl *Handler) RunCronJob(
	ctx context.Context,
	req *connect.Request[pb.RunCronJobRequest],
) (*connect.Response[pb.RunCronJobResponse], error) {
	job, err := impl.svc.RunCronJob(ctx, req.Msg.GetJobName())
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonCronJobRunFailed, apperror.Internal)
	}
	return connect.NewResponse(&pb.RunCronJobResponse{Run: scheduledRunProto(job)}), nil
}

func (impl *Handler) ListJobs(
	ctx context.Context,
	req *connect.Request[pb.ListJobsRequest],
) (*connect.Response[pb.ListJobsResponse], error) {
	page, err := impl.svc.ListJobs(ctx, adminmodel.JobsFilter{
		Kind:   req.Msg.GetKind(),
		State:  req.Msg.GetState(),
		Cursor: req.Msg.GetCursor(),
		Limit:  int(req.Msg.GetLimit()),
	})
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonJobsListFailed, apperror.Internal)
	}
	jobs := make([]*pb.Job, len(page.Jobs))
	for idx, job := range page.Jobs {
		jobs[idx] = jobProto(job)
	}
	queues := make([]*pb.JobQueue, len(page.Queues))
	for idx, queue := range page.Queues {
		queues[idx] = &pb.JobQueue{Name: queue.Name, Paused: queue.Paused}
	}
	return connect.NewResponse(&pb.ListJobsResponse{
		Jobs:       jobs,
		NextCursor: page.NextCursor,
		Queues:     queues,
		SyncPaused: page.SyncPaused,
	}), nil
}

func (impl *Handler) RetryJob(
	ctx context.Context,
	req *connect.Request[pb.RetryJobRequest],
) (*connect.Response[pb.RetryJobResponse], error) {
	job, err := impl.svc.RetryJob(ctx, req.Msg.GetId())
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonJobRetryFailed, apperror.Internal)
	}
	return connect.NewResponse(&pb.RetryJobResponse{Job: jobProto(job)}), nil
}

func (impl *Handler) SetSyncPipelinePaused(
	ctx context.Context,
	req *connect.Request[pb.SetSyncPipelinePausedRequest],
) (*connect.Response[pb.SetSyncPipelinePausedResponse], error) {
	paused := req.Msg.GetPaused()
	if err := impl.svc.SetSyncPipelinePaused(ctx, paused); err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonSyncPipelineUpdateFailed, apperror.Internal)
	}
	return connect.NewResponse(&pb.SetSyncPipelinePausedResponse{Paused: paused}), nil
}

// The RPCs below read tables River replaced. They stay in the v1 contract,
// deprecated, and answer as if those tables were empty.

func (impl *Handler) ListSyncRuns(
	ctx context.Context,
	_ *connect.Request[pb.ListSyncRunsRequest],
) (*connect.Response[pb.ListSyncRunsResponse], error) {
	page, err := impl.svc.ListJobs(ctx, adminmodel.JobsFilter{Limit: 1})
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonJobsListFailed, apperror.Internal)
	}
	return connect.NewResponse(&pb.ListSyncRunsResponse{
		Page:   protomapping.PageDescriptor(1, 0, 0),
		Paused: page.SyncPaused,
	}), nil
}

func (impl *Handler) ListSyncTasks(
	ctx context.Context,
	_ *connect.Request[pb.ListSyncTasksRequest],
) (*connect.Response[pb.ListSyncTasksResponse], error) {
	if err := impl.svc.ensureAdmin(ctx); err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.ListSyncTasksResponse{Page: protomapping.PageDescriptor(1, 0, 0)}), nil
}

func (impl *Handler) RetryDeadLetterSyncTasks(
	ctx context.Context,
	_ *connect.Request[pb.RetryDeadLetterSyncTasksRequest],
) (*connect.Response[pb.RetryDeadLetterSyncTasksResponse], error) {
	if err := impl.svc.ensureAdmin(ctx); err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.RetryDeadLetterSyncTasksResponse{}), nil
}

func (impl *Handler) ListScheduledRuns(
	ctx context.Context,
	_ *connect.Request[pb.ListScheduledRunsRequest],
) (*connect.Response[pb.ListScheduledRunsResponse], error) {
	if err := impl.svc.ensureAdmin(ctx); err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.ListScheduledRunsResponse{
		Page:   protomapping.PageDescriptor(1, 0, 0),
		Health: &pb.ScheduledRunQueueHealth{},
	}), nil
}

func (impl *Handler) RetryScheduledRun(
	ctx context.Context,
	_ *connect.Request[pb.RetryScheduledRunRequest],
) (*connect.Response[pb.RetryScheduledRunResponse], error) {
	if err := impl.svc.ensureAdmin(ctx); err != nil {
		return nil, err
	}
	return nil, apperror.NotFound(nil, apperror.ReasonJobNotFound)
}

func jobProto(job adminmodel.Job) *pb.Job {
	return &pb.Job{
		Id:          job.ID,
		Kind:        job.Kind,
		Queue:       job.Queue,
		State:       job.State,
		Attempt:     int32(job.Attempt),
		MaxAttempts: int32(job.MaxAttempts),
		LastError:   job.LastError,
		Args:        job.Args,
		CreatedAt:   formatTime(job.CreatedAt),
		ScheduledAt: formatTime(job.ScheduledAt),
		AttemptedAt: formatOptionalTime(job.AttemptedAt),
		FinalizedAt: formatOptionalTime(job.FinalizedAt),
	}
}

// scheduledRunProto describes a job in the vocabulary of ScheduledRun, which
// clients of ListCronJobs and RunCronJob read.
func scheduledRunProto(job adminmodel.Job) *pb.ScheduledRun {
	return &pb.ScheduledRun{
		Id:          job.ID,
		JobName:     job.Kind,
		ScheduledAt: formatTime(job.ScheduledAt),
		AvailableAt: formatTime(job.ScheduledAt),
		Status:      scheduledRunStatus(job.State),
		Attempts:    int32(job.Attempt),
		MaxAttempts: int32(job.MaxAttempts),
		LastError:   job.LastError,
		CreatedAt:   formatTime(job.CreatedAt),
		StartedAt:   formatOptionalTime(job.AttemptedAt),
		FinishedAt:  formatOptionalTime(job.FinalizedAt),
	}
}

func scheduledRunStatus(state string) string {
	switch state {
	case adminmodel.JobStateRunning:
		return "running"
	case adminmodel.JobStateCompleted:
		return "completed"
	case adminmodel.JobStateCancelled, adminmodel.JobStateDiscarded:
		return "failed"
	default:
		return "pending"
	}
}

func formatTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}

func formatOptionalTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return formatTime(*value)
}
