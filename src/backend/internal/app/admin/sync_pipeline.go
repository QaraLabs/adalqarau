package admin

import (
	"context"
	"time"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	sharedpb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const syncTimeLayout = "2006-01-02 15:04:05"

func (impl *Implementation) ListSyncRuns(
	ctx context.Context,
	req *connect.Request[pb.ListSyncRunsRequest],
) (*connect.Response[pb.ListSyncRunsResponse], error) {
	const op = "admin.Implementation.ListSyncRuns"

	filter := admin.SyncRunsFilter{Status: req.Msg.GetStatus()}
	if req.Msg.GetPagination() != nil {
		filter.Page = req.Msg.GetPagination().GetPage()
		filter.Limit = req.Msg.GetPagination().GetLimit()
	}

	result, err := impl.svc.ListSyncRuns(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список запусков синхронизации",
			human_error.Internal,
		)
	}

	runs := make([]*pb.SyncRun, len(result.Runs))
	for idx, run := range result.Runs {
		runs[idx] = &pb.SyncRun{
			Id:             run.ID,
			Mode:           run.Mode,
			SyncFrom:       formatSyncTime(run.SyncFrom),
			SyncTo:         formatSyncTime(run.SyncTo),
			Status:         run.Status,
			ErrorMessage:   run.ErrorMessage,
			CreatedAt:      formatSyncTime(run.CreatedAt),
			UpdatedAt:      formatSyncTime(run.UpdatedAt),
			CompletedAt:    formatOptionalSyncTime(run.CompletedAt),
			TotalTasks:     run.TotalTasks,
			PendingTasks:   run.PendingTasks,
			RunningTasks:   run.RunningTasks,
			CompletedTasks: run.CompletedTasks,
			ErrorTasks:     run.ErrorTasks,
		}
	}

	return connect.NewResponse(&pb.ListSyncRunsResponse{
		Runs: runs,
		Page: syncPageDescriptor(
			result.CurrentPage,
			result.TotalPages,
			result.TotalCount,
			result.CurrentLimit,
		),
	}), nil
}

func (impl *Implementation) ListSyncTasks(
	ctx context.Context,
	req *connect.Request[pb.ListSyncTasksRequest],
) (*connect.Response[pb.ListSyncTasksResponse], error) {
	const op = "admin.Implementation.ListSyncTasks"

	filter := admin.SyncTasksFilter{Status: req.Msg.GetStatus()}
	if req.Msg.GetPagination() != nil {
		filter.Page = req.Msg.GetPagination().GetPage()
		filter.Limit = req.Msg.GetPagination().GetLimit()
	}
	runIDField := req.Msg.ProtoReflect().Descriptor().Fields().ByName("run_id")
	if runIDField != nil && req.Msg.ProtoReflect().Has(runIDField) {
		runID := req.Msg.GetRunId()
		filter.RunID = &runID
	}

	result, err := impl.svc.ListSyncTasks(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список задач синхронизации",
			human_error.Internal,
		)
	}

	tasks := make([]*pb.SyncTask, len(result.Tasks))
	for idx, task := range result.Tasks {
		tasks[idx] = &pb.SyncTask{
			Id:              task.ID,
			RunId:           task.RunID,
			SyncFrom:        formatSyncTime(task.SyncFrom),
			SyncTo:          formatSyncTime(task.SyncTo),
			CursorAfter:     task.CursorAfter,
			Status:          task.Status,
			Attempts:        task.Attempts,
			LeaseOwner:      task.LeaseOwner,
			LeasedUntil:     formatOptionalSyncTime(task.LeasedUntil),
			ContractsSynced: task.ContractsSynced,
			LastError:       task.LastError,
			CreatedAt:       formatSyncTime(task.CreatedAt),
			UpdatedAt:       formatSyncTime(task.UpdatedAt),
			CompletedAt:     formatOptionalSyncTime(task.CompletedAt),
		}
	}

	return connect.NewResponse(&pb.ListSyncTasksResponse{
		Tasks: tasks,
		Page: syncPageDescriptor(
			result.CurrentPage,
			result.TotalPages,
			result.TotalCount,
			result.CurrentLimit,
		),
	}), nil
}

func (impl *Implementation) RetryDeadLetterSyncTasks(
	ctx context.Context,
	req *connect.Request[pb.RetryDeadLetterSyncTasksRequest],
) (*connect.Response[pb.RetryDeadLetterSyncTasksResponse], error) {
	const op = "admin.Implementation.RetryDeadLetterSyncTasks"

	count, err := impl.svc.RetryDeadLetterSyncTasks(ctx, req.Msg.GetTaskIds())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось повторить задачи синхронизации",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.RetryDeadLetterSyncTasksResponse{
		RetriedCount: count,
	}), nil
}

func (impl *Implementation) SetSyncPipelinePaused(
	ctx context.Context,
	req *connect.Request[pb.SetSyncPipelinePausedRequest],
) (*connect.Response[pb.SetSyncPipelinePausedResponse], error) {
	const op = "admin.Implementation.SetSyncPipelinePaused"

	paused := req.Msg.GetPaused()
	if err := impl.svc.SetSyncPipelinePaused(ctx, paused); err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось изменить состояние pipeline синхронизации",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.SetSyncPipelinePausedResponse{Paused: paused}), nil
}

func (impl *Implementation) ListScheduledRuns(
	ctx context.Context,
	req *connect.Request[pb.ListScheduledRunsRequest],
) (*connect.Response[pb.ListScheduledRunsResponse], error) {
	const op = "admin.Implementation.ListScheduledRuns"
	filter := admin.ScheduledRunsFilter{
		JobName: req.Msg.GetJobName(),
		Status:  req.Msg.GetStatus(),
	}
	if req.Msg.GetPagination() != nil {
		filter.Page = req.Msg.GetPagination().GetPage()
		filter.Limit = req.Msg.GetPagination().GetLimit()
	}
	result, health, err := impl.svc.ListScheduledRuns(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список фоновых заданий",
			human_error.Internal,
		)
	}
	runs := make([]*pb.ScheduledRun, len(result.Runs))
	for idx, run := range result.Runs {
		runs[idx] = scheduledRunProto(run)
	}
	processes := make([]*pb.OperationalProcessHeartbeat, len(health.Processes))
	for idx, process := range health.Processes {
		processes[idx] = &pb.OperationalProcessHeartbeat{
			ProcessName: process.ProcessName,
			InstanceId:  process.InstanceID,
			HeartbeatAt: formatSyncTime(process.HeartbeatAt),
		}
	}
	return connect.NewResponse(&pb.ListScheduledRunsResponse{
		Runs: runs,
		Page: syncPageDescriptor(
			result.CurrentPage,
			result.TotalPages,
			result.TotalCount,
			result.CurrentLimit,
		),
		Health: &pb.ScheduledRunQueueHealth{
			PendingCount:            health.PendingCount,
			TerminalFailureCount:    health.TerminalFailureCount,
			OldestPendingAt:         formatOptionalSyncTime(health.OldestPendingAt),
			OldestPendingAgeSeconds: health.OldestPendingAgeSeconds,
			Processes:               processes,
		},
	}), nil
}

func (impl *Implementation) RetryScheduledRun(
	ctx context.Context,
	req *connect.Request[pb.RetryScheduledRunRequest],
) (*connect.Response[pb.RetryScheduledRunResponse], error) {
	const op = "admin.Implementation.RetryScheduledRun"
	run, err := impl.svc.RetryScheduledRun(ctx, req.Msg.GetId())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось повторить фоновое задание",
			human_error.Internal,
		)
	}
	return connect.NewResponse(&pb.RetryScheduledRunResponse{
		Run: scheduledRunProto(run),
	}), nil
}

func scheduledRunProto(run admin.ScheduledRun) *pb.ScheduledRun {
	return &pb.ScheduledRun{
		Id:             run.ID,
		JobName:        run.JobName,
		ScheduledAt:    formatSyncTime(run.ScheduledAt),
		AvailableAt:    formatSyncTime(run.AvailableAt),
		Status:         run.Status,
		Attempts:       run.Attempts,
		MaxAttempts:    run.MaxAttempts,
		LeaseOwner:     run.LeaseOwner,
		LeaseExpiresAt: formatOptionalSyncTime(run.LeaseExpiresAt),
		HeartbeatAt:    formatOptionalSyncTime(run.HeartbeatAt),
		LastError:      run.LastError,
		CreatedAt:      formatSyncTime(run.CreatedAt),
		StartedAt:      formatOptionalSyncTime(run.StartedAt),
		FinishedAt:     formatOptionalSyncTime(run.FinishedAt),
	}
}

func syncPageDescriptor(
	currentPage int32,
	totalPages int32,
	totalCount int64,
	currentLimit int32,
) *sharedpb.PageDescriptor {
	return &sharedpb.PageDescriptor{
		CurrentPage:  currentPage,
		TotalPages:   totalPages,
		TotalCount:   int32(totalCount),
		CurrentLimit: currentLimit,
	}
}

func formatSyncTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(syncTimeLayout)
}

func formatOptionalSyncTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return formatSyncTime(*value)
}
