package admin

import (
	"context"
	"errors"
	"slices"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
)

// JobControl is the background job engine as administrators see it.
type JobControl interface {
	ScheduledJobs(context.Context) ([]adminmodel.CronJob, error)
	RunScheduledJob(ctx context.Context, kind string) (adminmodel.Job, error)
	ListJobs(context.Context, adminmodel.JobsFilter) (adminmodel.JobsPage, error)
	RetryJob(ctx context.Context, id int64) (adminmodel.Job, error)
	SetSyncPaused(ctx context.Context, paused bool) error
}

const maxJobsPage = 200

func (s *Service) ListCronJobs(ctx context.Context) ([]adminmodel.CronJob, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return nil, err
	}
	return s.jobs.ScheduledJobs(ctx)
}

func (s *Service) RunCronJob(ctx context.Context, jobName string) (adminmodel.Job, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return adminmodel.Job{}, err
	}
	if jobName == "" {
		return adminmodel.Job{}, apperror.BadRequest(nil, apperror.ReasonCronJobRequired)
	}
	job, err := s.jobs.RunScheduledJob(ctx, jobName)
	if errors.Is(err, adminmodel.ErrNotFound) {
		return adminmodel.Job{}, apperror.NotFound(err, apperror.ReasonEnabledCronJobNotFound)
	}
	return job, err
}

func (s *Service) ListJobs(ctx context.Context, filter adminmodel.JobsFilter) (adminmodel.JobsPage, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return adminmodel.JobsPage{}, err
	}
	if filter.State != "" && !slices.Contains(adminmodel.JobStates, filter.State) {
		return adminmodel.JobsPage{}, apperror.BadRequest(nil, apperror.ReasonInvalidJobState)
	}
	if filter.Limit < 0 || filter.Limit > maxJobsPage {
		return adminmodel.JobsPage{}, apperror.BadRequest(nil, apperror.ReasonInvalidPagination)
	}
	page, err := s.jobs.ListJobs(ctx, filter)
	if errors.Is(err, adminmodel.ErrInvalidCursor) {
		return adminmodel.JobsPage{}, apperror.BadRequest(err, apperror.ReasonInvalidJobsCursor)
	}
	return page, err
}

func (s *Service) RetryJob(ctx context.Context, id int64) (adminmodel.Job, error) {
	if err := s.ensureAdmin(ctx); err != nil {
		return adminmodel.Job{}, err
	}
	if id <= 0 {
		return adminmodel.Job{}, apperror.BadRequest(nil, apperror.ReasonInvalidJobID)
	}
	job, err := s.jobs.RetryJob(ctx, id)
	if errors.Is(err, adminmodel.ErrNotFound) {
		return adminmodel.Job{}, apperror.NotFound(err, apperror.ReasonJobNotFound)
	}
	return job, err
}

// SetSyncPipelinePaused pauses or resumes contract synchronization.
func (s *Service) SetSyncPipelinePaused(ctx context.Context, paused bool) error {
	if err := s.ensureAdmin(ctx); err != nil {
		return err
	}
	err := s.jobs.SetSyncPaused(ctx, paused)
	if errors.Is(err, adminmodel.ErrNotFound) {
		return apperror.NotFound(err, apperror.ReasonSyncQueuesNotReady)
	}
	return err
}
