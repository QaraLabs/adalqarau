package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	"github.com/riverqueue/river"
)

const (
	runHeartbeatInterval = 30 * time.Second
	runPersistTimeout    = 10 * time.Second
	// A second occurrence of a running job checks again after this long.
	defaultBusyDelay = 30 * time.Second
	// A run interrupted by shutdown resumes shortly after the next start.
	shutdownResumeDelay = 10 * time.Second
	// Fallback for a job without a configured timeout. River's rescue
	// threshold is derived from it and must stay above every job timeout.
	maxJobTimeout = 24 * time.Hour
)

// RunArgs binds a River job to the scheduled run it executes.
type RunArgs struct {
	RunID   int64  `json:"run_id"`
	JobName string `json:"job_name"`
}

func (RunArgs) Kind() string { return "scheduled_run" }

type runLedger interface {
	Start(context.Context, int64, int64, string) (scheduledrunrepo.Run, bool, error)
	ExtendHeartbeat(context.Context, scheduledrunrepo.Run) error
	Finish(context.Context, scheduledrunrepo.Run, string, string, string) error
	RetryLater(context.Context, scheduledrunrepo.Run, error, time.Time) error
	Defer(context.Context, scheduledrunrepo.Run, time.Duration) error
	LastFingerprint(context.Context, string) (string, error)
	LastCompletedRunID(context.Context, []string) (int64, error)
	InputState(context.Context) (scheduledrunrepo.InputState, error)
}

// jobFinder resolves a job definition by name.
type jobFinder func(name string) (cronjobs.Job, error)

// runWorker executes one scheduled run and keeps its ledger row in step with
// what River does to the job.
type runWorker struct {
	river.WorkerDefaults[RunArgs]

	logger     *slog.Logger
	cfg        *config.Config
	find       jobFinder
	runs       runLedger
	instanceID string
	// dependencies returns the handler dependencies for a queue.
	dependencies func(queue string) cronjobs.Dependencies
	// backoff spaces the attempts of a failing run.
	backoff func(queue string, attempt int) time.Duration
	// busyDelay is how long a second occurrence of a running job waits.
	busyDelay time.Duration
	// heartbeatEvery is how often a running handler renews its heartbeat.
	heartbeatEvery time.Duration
	// stopping reports that the process is shutting down.
	stopping func() bool
	// settled is called after a run reaches a terminal status.
	settled func(ctx context.Context, run scheduledrunrepo.Run, status string, runErr error)
}

func (w *runWorker) Timeout(job *river.Job[RunArgs]) time.Duration {
	definition, err := w.find(job.Args.JobName)
	if err != nil {
		return 0
	}
	return jobTimeout(definition.Config)
}

func (w *runWorker) NextRetry(job *river.Job[RunArgs]) time.Time {
	return time.Now().Add(w.backoff(w.queueOf(job.Args.JobName), job.Attempt))
}

func (w *runWorker) Work(ctx context.Context, job *river.Job[RunArgs]) error {
	run, started, err := w.runs.Start(ctx, job.Args.RunID, job.ID, w.instanceID)
	if errors.Is(err, scheduledrunrepo.ErrJobBusy) {
		return river.JobSnooze(w.busyDelay)
	}
	if err != nil {
		// The run was not started, so nothing was attempted. Returning the
		// error would spend a River attempt the ledger never counted.
		w.logger.WarnContext(ctx, "Scheduled run could not be started; trying again",
			slog.Int64("run_id", job.Args.RunID), logging.WithError(err))
		return river.JobSnooze(w.busyDelay)
	}
	if !started {
		// The run is terminal or was handed to another job after this one
		// stalled. There is nothing left for this job to do.
		return nil
	}

	definition, err := w.find(run.JobName)
	if err != nil {
		return w.fail(ctx, run, err, river.JobCancel(err))
	}

	fingerprint := w.inputFingerprint(ctx, run, definition)
	if fingerprint != "" {
		last, lastErr := w.runs.LastFingerprint(ctx, run.JobName)
		if lastErr == nil && last == fingerprint {
			w.logger.InfoContext(ctx, "Scheduled run skipped: inputs unchanged", slog.String("job", run.JobName))
			return w.finish(ctx, run, scheduledrunrepo.StatusSkipped, fingerprint)
		}
	}

	handlerCtx, cancelHandler := context.WithCancel(ctx)
	heartbeatDone := make(chan struct{})
	go w.heartbeat(handlerCtx, cancelHandler, run, heartbeatDone)
	dependencies := w.dependencies(definition.Queue)
	dependencies.ScheduledAt = run.ScheduledAt
	runErr := definition.Handler(handlerCtx, w.cfg, dependencies)
	cancelHandler()
	<-heartbeatDone

	switch {
	case runErr == nil:
		return w.finish(ctx, run, scheduledrunrepo.StatusCompleted, fingerprint)
	case w.stopping():
		// Shutdown interrupted the handler; the attempt did not fail.
		if deferErr := w.persist(ctx, func(persistCtx context.Context) error {
			return w.runs.Defer(persistCtx, run, shutdownResumeDelay)
		}); deferErr != nil {
			return deferErr
		}
		return river.JobSnooze(shutdownResumeDelay)
	case !contractservice.IsProcurementRetryable(runErr):
		// The source rejected the request itself; repeating it cannot succeed.
		return w.fail(ctx, run, runErr, river.JobCancel(runErr))
	case job.Attempt >= job.MaxAttempts:
		return w.fail(ctx, run, runErr, runErr)
	default:
		retryAt := time.Now().Add(w.backoff(definition.Queue, job.Attempt))
		if retryErr := w.persist(ctx, func(persistCtx context.Context) error {
			return w.runs.RetryLater(persistCtx, run, runErr, retryAt)
		}); retryErr != nil {
			return errors.Join(runErr, retryErr)
		}
		return runErr
	}
}

func (w *runWorker) finish(ctx context.Context, run scheduledrunrepo.Run, status, fingerprint string) error {
	if err := w.persist(ctx, func(persistCtx context.Context) error {
		return w.runs.Finish(persistCtx, run, status, "", fingerprint)
	}); err != nil {
		return err
	}
	w.settled(context.WithoutCancel(ctx), run, status, nil)
	return nil
}

// fail records a terminal failure and returns result, the outcome River sees.
func (w *runWorker) fail(ctx context.Context, run scheduledrunrepo.Run, runErr, result error) error {
	if err := w.persist(ctx, func(persistCtx context.Context) error {
		return w.runs.Finish(persistCtx, run, scheduledrunrepo.StatusFailed, runErr.Error(), "")
	}); err != nil {
		return errors.Join(runErr, err)
	}
	w.settled(context.WithoutCancel(ctx), run, scheduledrunrepo.StatusFailed, runErr)
	return result
}

// persist writes run state even when the job context is already cancelled.
func (w *runWorker) persist(ctx context.Context, write func(context.Context) error) error {
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), runPersistTimeout)
	defer cancel()
	return write(persistCtx)
}

func (w *runWorker) heartbeat(
	ctx context.Context,
	cancelHandler context.CancelFunc,
	run scheduledrunrepo.Run,
	done chan<- struct{},
) {
	defer close(done)
	ticker := time.NewTicker(w.heartbeatEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			beatCtx, cancelBeat := context.WithTimeout(ctx, runPersistTimeout)
			err := w.runs.ExtendHeartbeat(beatCtx, run)
			cancelBeat()
			switch {
			case err == nil || ctx.Err() != nil:
			case errors.Is(err, scheduledrunrepo.ErrRunNotBound):
				// The dispatcher gave the run to another job; continuing
				// would duplicate its work.
				w.logger.ErrorContext(ctx, "Scheduled run lost its binding; stopping handler",
					slog.Int64("run_id", run.ID), logging.WithError(err))
				cancelHandler()
				return
			default:
				// A missed beat is tolerated: the run is only treated as
				// orphaned after several in a row.
				w.logger.WarnContext(ctx, "Scheduled run heartbeat failed",
					slog.Int64("run_id", run.ID), logging.WithError(err))
			}
		}
	}
}

// inputFingerprint identifies everything a skippable pipeline step reads. It
// returns an empty string when the step must run regardless.
func (w *runWorker) inputFingerprint(
	ctx context.Context,
	run scheduledrunrepo.Run,
	definition cronjobs.Job,
) string {
	if run.AnalysisRunID == 0 || definition.Nightly == nil || !definition.Nightly.SkipUnchanged {
		return ""
	}
	state, err := w.runs.InputState(ctx)
	if err != nil {
		w.logger.WarnContext(ctx, "Input fingerprint unavailable; running step",
			slog.String("job", run.JobName), logging.WithError(err))
		return ""
	}
	upstream, err := w.runs.LastCompletedRunID(ctx, definition.Nightly.After)
	if err != nil {
		w.logger.WarnContext(ctx, "Input fingerprint unavailable; running step",
			slog.String("job", run.JobName), logging.WithError(err))
		return ""
	}
	return fingerprintOf(run.JobName, state, upstream, run.ScheduledAt)
}

func (w *runWorker) queueOf(jobName string) string {
	definition, err := w.find(jobName)
	if err != nil {
		return cronjobs.QueueMaintenance
	}
	return definition.Queue
}

func jobTimeout(jobConfig config.JobConfig) time.Duration {
	timeout, err := time.ParseDuration(jobConfig.GetTimeout())
	if err != nil || timeout <= 0 || timeout > maxJobTimeout {
		return maxJobTimeout
	}
	return timeout
}

// retryBackoff spaces attempts by queue. Ingest waits on an external source
// whose outages last minutes to hours, so its attempts are spread further
// apart than a failed local computation.
func retryBackoff(queue string, attempt int) time.Duration {
	attempt = max(attempt, 1)
	if queue == cronjobs.QueueIngest {
		switch attempt {
		case 1:
			return 5 * time.Minute
		case 2:
			return 15 * time.Minute
		default:
			return 30 * time.Minute
		}
	}
	const (
		base    = time.Minute
		maximum = 15 * time.Minute
	)
	if attempt >= 5 {
		return maximum
	}
	return min(base<<(attempt-1), maximum)
}

func describeFailure(jobName string, runErr error) string {
	return fmt.Sprintf("Job %s failed after its final attempt: %v", jobName, runErr)
}
