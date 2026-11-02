package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/cron"
	robfigcron "github.com/robfig/cron/v3"
)

var cronParser = robfigcron.NewParser(
	robfigcron.Second |
		robfigcron.Minute |
		robfigcron.Hour |
		robfigcron.Dom |
		robfigcron.Month |
		robfigcron.Dow |
		robfigcron.Descriptor,
)

// newScheduler registers every job definition and returns a cron scheduler
// that adds a pending scheduled run each time an expression fires.
//
// Nightly pipeline steps have no expression of their own. They are stored with
// the pipeline's expression so the admin view shows when they will next run.
func newScheduler(
	ctx context.Context,
	logger *slog.Logger,
	cfg *config.Config,
	runs *scheduledrunrepo.Repository,
	wake func(),
	now time.Time,
) (*robfigcron.Cron, error) {
	scheduler := robfigcron.New(robfigcron.WithLocation(now.Location()))
	jobs := cronjobs.All(cfg)

	pipeline, err := cronjobs.Find(cfg, cronjobs.NightlyAnalysisJob)
	if err != nil {
		return nil, err
	}
	pipelineSchedule, err := enabledSchedule(pipeline, now)
	if err != nil {
		return nil, err
	}
	var pipelineJobs []string

	jobNames := make([]string, 0, len(jobs))
	for _, job := range jobs {
		jobNames = append(jobNames, job.Name)
		maxAttempts := cron.JobMaxAttempts(job.Config)

		if job.Nightly != nil {
			if !job.Config.IsEnabled() || pipelineSchedule == nil {
				if err = runs.DisableJob(ctx, job.Name, maxAttempts); err != nil {
					return nil, err
				}
				continue
			}
			if err = runs.StoreJob(ctx, job.Name, pipeline.Config.GetSchedule(), maxAttempts,
				pipelineSchedule.Next(now)); err != nil {
				return nil, err
			}
			pipelineJobs = append(pipelineJobs, job.Name)
			continue
		}

		schedule, scheduleErr := enabledSchedule(job, now)
		if scheduleErr != nil {
			return nil, scheduleErr
		}
		if schedule == nil {
			if err = runs.DisableJob(ctx, job.Name, maxAttempts); err != nil {
				return nil, err
			}
			continue
		}
		expression := job.Config.GetSchedule()
		if err = runs.ReconcileJob(ctx, job.Name, expression, maxAttempts,
			schedule.Next(now), now, job.CatchUp); err != nil {
			return nil, err
		}

		scheduler.Schedule(schedule, robfigcron.FuncJob(func() {
			fired := time.Now()
			if enqueueErr := runs.Enqueue(ctx, job.Name, scheduledOccurrence(fired), maxAttempts); enqueueErr != nil {
				logger.ErrorContext(ctx, "Cron job enqueue failed",
					slog.String("job", job.Name), logging.WithError(enqueueErr))
				return
			}
			wake()
			follows := []string{job.Name}
			if job.Name == cronjobs.NightlyAnalysisJob {
				// The steps share the pipeline's next occurrence.
				follows = append(follows, pipelineJobs...)
			}
			if updateErr := runs.SetNextRun(ctx, follows, schedule.Next(fired.In(now.Location()))); updateErr != nil {
				logger.ErrorContext(ctx, "Cron job next run update failed",
					slog.String("job", job.Name), logging.WithError(updateErr))
			}
		}))
		logger.InfoContext(ctx, "Cron job scheduled",
			slog.String("job", job.Name), slog.String("schedule", expression))
	}
	if err = runs.DeleteMissingJobs(ctx, jobNames); err != nil {
		return nil, err
	}
	return scheduler, nil
}

// enabledSchedule returns the parsed expression of an enabled, scheduled job,
// or nil when the job does not fire on its own.
func enabledSchedule(job cronjobs.Job, now time.Time) (robfigcron.Schedule, error) {
	expression := job.Config.GetSchedule()
	if !job.Config.IsEnabled() || expression == "" {
		return nil, nil
	}
	schedule, err := parseSchedule(expression, now)
	if err != nil {
		return nil, fmt.Errorf("parse cron job %s schedule: %w", job.Name, err)
	}
	return schedule, nil
}

func parseSchedule(expression string, now time.Time) (robfigcron.Schedule, error) {
	parsed, err := cronParser.Parse(expression)
	if err != nil {
		return nil, err
	}
	next := parsed.Next(now)
	if interval := parsed.Next(next).Sub(next); interval < time.Minute {
		return nil, fmt.Errorf("schedule interval too frequent: %v (minimum: %v)", interval, time.Minute)
	}
	return parsed, nil
}

func scheduledOccurrence(now time.Time) time.Time {
	return now.UTC().Truncate(time.Minute)
}
