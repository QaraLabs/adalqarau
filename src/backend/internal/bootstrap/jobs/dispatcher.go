package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

const (
	// The poll is a safety net: scheduler fires and finished runs wake the
	// dispatcher directly. It also picks up runs the admin API adds.
	dispatchPollInterval = 5 * time.Second
	dispatchBatchSize    = 50
	// A running row without a heartbeat for this long lost its worker.
	orphanAfter = 2 * time.Minute
	// A run still waiting this long after its retry time is checked against River.
	staleBoundAfter       = 10 * time.Minute
	staleBoundCheckEvery  = 12
	staleBoundBatchSize   = 200
	dispatchRoundDeadline = 30 * time.Second
)

type jobInserter interface {
	InsertTx(context.Context, pgx.Tx, river.JobArgs, *river.InsertOpts) (*rivertype.JobInsertResult, error)
	JobGet(context.Context, int64) (*rivertype.JobRow, error)
	JobCancel(context.Context, int64) (*rivertype.JobRow, error)
}

type txBeginner interface {
	Begin(context.Context) (pgx.Tx, error)
}

// dispatcher is the single path from a ready scheduled run to a River job.
type dispatcher struct {
	logger    *slog.Logger
	find      jobFinder
	pool      txBeginner
	runs      *scheduledrunrepo.Repository
	runsForTx func(pgx.Tx) *scheduledrunrepo.Repository
	jobs      jobInserter
	wake      chan struct{}
	// orphaned is called for a run whose worker stopped and that has no
	// attempts left.
	orphaned func(ctx context.Context, orphan scheduledrunrepo.Orphan)
	// closeAnalysisRun closes an analysis run whose steps are all terminal.
	closeAnalysisRun func(ctx context.Context, analysisRunID int64)
}

// Wake asks for a dispatch round without waiting for the next poll.
func (d *dispatcher) Wake() {
	select {
	case d.wake <- struct{}{}:
	default:
	}
}

func (d *dispatcher) loop(ctx context.Context) {
	ticker := time.NewTicker(dispatchPollInterval)
	defer ticker.Stop()
	for round := 0; ; round++ {
		roundCtx, cancel := context.WithTimeout(ctx, dispatchRoundDeadline)
		if err := d.round(roundCtx, round%staleBoundCheckEvery == 0); err != nil && ctx.Err() == nil {
			d.logger.ErrorContext(ctx, "Scheduled run dispatch failed", logging.WithError(err))
		}
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-d.wake:
		}
	}
}

func (d *dispatcher) round(ctx context.Context, checkStaleBound bool) error {
	var failures []error
	if err := d.recoverOrphans(ctx); err != nil {
		failures = append(failures, err)
	}
	if checkStaleBound {
		if err := d.releaseStaleBound(ctx); err != nil {
			failures = append(failures, err)
		}
		if err := d.closeFinishedAnalysisRuns(ctx); err != nil {
			failures = append(failures, err)
		}
	}
	for {
		dispatched, err := d.dispatch(ctx)
		if err != nil {
			failures = append(failures, err)
			break
		}
		if dispatched < dispatchBatchSize {
			break
		}
	}
	return errors.Join(failures...)
}

// dispatch binds ready runs to new River jobs. The run lock, the job insert,
// and the binding share one transaction, so a run never has two live jobs.
func (d *dispatcher) dispatch(ctx context.Context) (int, error) {
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin dispatch: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	runs := d.runsForTx(tx)
	ready, err := runs.ClaimDispatchable(ctx, dispatchBatchSize)
	if err != nil {
		return 0, err
	}
	for _, run := range ready {
		inserted, insertErr := d.jobs.InsertTx(ctx, tx,
			RunArgs{RunID: run.ID, JobName: run.JobName},
			&river.InsertOpts{
				Queue:       d.queueOf(run.JobName),
				MaxAttempts: max(run.MaxAttempts-run.Attempts, 1),
			})
		if insertErr != nil {
			return 0, fmt.Errorf("insert River job for run %d: %w", run.ID, insertErr)
		}
		if err = runs.Bind(ctx, run.ID, inserted.Job.ID); err != nil {
			return 0, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit dispatch: %w", err)
	}
	if len(ready) > 0 {
		d.logger.InfoContext(ctx, "Scheduled runs dispatched", slog.Int("runs", len(ready)))
	}
	return len(ready), nil
}

// recoverOrphans returns runs whose worker died to the dispatcher. The River
// job of such a run stays "running" until River rescues it, so it is cancelled
// here; the worker also ignores any job its run is no longer bound to.
func (d *dispatcher) recoverOrphans(ctx context.Context) error {
	orphans, err := d.runs.RecoverOrphans(ctx, orphanAfter)
	if err != nil {
		return err
	}
	for _, orphan := range orphans {
		d.logger.WarnContext(ctx, "Scheduled run lost its worker",
			slog.Int64("run_id", orphan.ID),
			slog.String("job", orphan.JobName),
			slog.String("status", orphan.Status))
		d.cancelJob(ctx, orphan.RiverJobID)
		if orphan.Status == scheduledrunrepo.StatusFailed {
			d.orphaned(ctx, orphan)
		}
	}
	return nil
}

// releaseStaleBound unbinds runs that wait on a River job that will never run
// them: one that is gone, finished, or stuck "running" after a crash while the
// run itself was already returned to pending.
func (d *dispatcher) releaseStaleBound(ctx context.Context) error {
	bound, err := d.runs.ListStaleBound(ctx, staleBoundAfter, staleBoundBatchSize)
	if err != nil {
		return err
	}
	for _, run := range bound {
		job, getErr := d.jobs.JobGet(ctx, run.RiverJobID)
		switch {
		case errors.Is(getErr, river.ErrNotFound):
		case getErr != nil:
			return fmt.Errorf("get River job %d: %w", run.RiverJobID, getErr)
		case job.State == rivertype.JobStateAvailable ||
			job.State == rivertype.JobStateScheduled ||
			job.State == rivertype.JobStateRetryable ||
			job.State == rivertype.JobStatePending:
			// River still intends to run it.
			continue
		case job.State == rivertype.JobStateRunning && job.AttemptedAt != nil &&
			time.Since(*job.AttemptedAt) < staleBoundAfter:
			// The worker fetched it moments ago and is about to mark the run
			// as running. Only a job that has "run" this long without doing
			// so lost its worker.
			continue
		default:
			d.cancelJob(ctx, run.RiverJobID)
		}
		d.logger.WarnContext(ctx, "Scheduled run released from a dead River job",
			slog.Int64("run_id", run.ID), slog.String("job", run.JobName))
		if err = d.runs.Unbind(ctx, run); err != nil {
			return err
		}
	}
	return nil
}

// closeFinishedAnalysisRuns is the backstop for runs that the worker could not
// close when their last step settled: a failed write, a crash between the
// step's commit and the close, or a night without any enabled step.
func (d *dispatcher) closeFinishedAnalysisRuns(ctx context.Context) error {
	open, err := d.runs.OpenAnalysisRunIDs(ctx)
	if err != nil {
		return err
	}
	for _, id := range open {
		d.closeAnalysisRun(ctx, id)
	}
	return nil
}

func (d *dispatcher) cancelJob(ctx context.Context, riverJobID int64) {
	if riverJobID == 0 {
		return
	}
	if _, err := d.jobs.JobCancel(ctx, riverJobID); err != nil && !errors.Is(err, river.ErrNotFound) {
		d.logger.WarnContext(ctx, "River job cancel failed",
			slog.Int64("river_job_id", riverJobID), logging.WithError(err))
	}
}

func (d *dispatcher) queueOf(jobName string) string {
	definition, err := d.find(jobName)
	if err != nil {
		// The worker fails an unknown job permanently; it still needs a lane.
		return cronjobs.QueueMaintenance
	}
	return definition.Queue
}
