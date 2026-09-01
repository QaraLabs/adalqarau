package admin

import (
	"context"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1/adminv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
)

type service interface {
	ClearAllExports(context.Context) (int64, error)
	DeleteCompanyReport(context.Context, int64) error
	DeleteUnload(context.Context, int64) error
	GetCompanyReports(context.Context, admin.CompanyReportsFilter) (admin.CompanyReportsResult, error)
	GetUnloads(context.Context, admin.UnloadsFilter) (admin.UnloadsResult, error)
	ListCronJobs(context.Context) ([]adminmodel.CronJob, error)
	ListIndicatorAccessFlags(context.Context) ([]adminmodel.IndicatorAccessFlag, error)
	ListScheduledRuns(
		context.Context,
		admin.ScheduledRunsFilter,
	) (admin.ScheduledRunsResult, admin.ScheduledRunQueueHealth, error)
	ListSyncRuns(context.Context, admin.SyncRunsFilter) (admin.SyncRunsResult, error)
	ListSyncTasks(context.Context, admin.SyncTasksFilter) (admin.SyncTasksResult, error)
	RetryDeadLetterSyncTasks(context.Context, []int64) (int64, error)
	RetryScheduledRun(context.Context, int64) (admin.ScheduledRun, error)
	RunCronJob(context.Context, string) (admin.ScheduledRun, error)
	SetSyncPipelinePaused(context.Context, bool) error
	UpdateIndicatorAccessFlag(
		context.Context,
		adminmodel.Indicator,
		bool,
		authmodel.UserRoles,
	) (adminmodel.IndicatorAccessFlag, error)
}

type Implementation struct {
	svc service
}

// Ensure Implementation implements the Connect handler interface.
var _ adminv1connect.AdminServiceHandler = (*Implementation)(nil)

func NewAdminServiceServer(svc service) *Implementation {
	return &Implementation{svc: svc}
}
