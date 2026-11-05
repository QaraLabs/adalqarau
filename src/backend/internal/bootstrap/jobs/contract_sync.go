package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/syncpipeline"
	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

const (
	// archivalBudget bounds one attempt at an archival year. The job then
	// steps aside for other work in its queue and continues where it stopped.
	archivalBudget  = 10 * time.Minute
	archivalTimeout = archivalBudget + 10*time.Minute
	tenderTimeout   = 5 * time.Minute
	tenderRetry     = 10 * time.Minute
)

// syncContractsWorker fetches every contract updated since the previous
// window. It keeps its window as a River resumable cursor, saved after every
// stored page, so a retry or a restart continues after the last stored page.
type syncContractsWorker struct {
	river.WorkerDefaults[SyncContractsArgs]

	deps *dependencies
	job  scheduledJob
}

func (w *syncContractsWorker) Timeout(*river.Job[SyncContractsArgs]) time.Duration {
	return jobTimeout(w.job.config)
}

func (w *syncContractsWorker) NextRetry(job *river.Job[SyncContractsArgs]) time.Time {
	return time.Now().Add(retryBackoff(QueueSync, job.Attempt))
}

func (w *syncContractsWorker) Work(ctx context.Context, job *river.Job[SyncContractsArgs]) error {
	d := w.deps
	// The archival backfill runs beside the windows, one job per year that
	// has not finished.
	if err := d.planArchivalYears(ctx); err != nil {
		return err
	}

	var syncErr error
	river.ResumableStepCursor(ctx, "window", nil, func(ctx context.Context, window syncing.Window) error {
		if window.To.IsZero() {
			if window, syncErr = d.contractSync.PlanWindow(ctx, job.Args.Occurrence); syncErr != nil {
				return syncErr
			}
		}
		syncErr = d.contractSync.SyncWindow(ctx, window, d.observeTenders,
			func(ctx context.Context, progress syncing.Window) error {
				return d.saveCursor(ctx, job, progress)
			})
		return syncErr
	})
	return d.alerts.settle(ctx, job.Kind, syncErr)
}

// saveCursor stores the window's progress on the job at once rather than when
// the attempt ends, so it survives a crash.
func (d *dependencies) saveCursor(ctx context.Context, job *river.Job[SyncContractsArgs], window syncing.Window) error {
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin cursor update: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if _, err = river.ResumableSetStepCursorTx[*riverpgxv5.Driver](ctx, tx, job, window); err != nil {
		return fmt.Errorf("save window cursor: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit window cursor: %w", err)
	}
	return nil
}

func (d *dependencies) planArchivalYears(ctx context.Context) error {
	years, err := d.contractSync.IncompleteArchivalYears(ctx, time.Now())
	if err != nil {
		return err
	}
	if len(years) == 0 {
		return nil
	}
	params := make([]river.InsertManyParams, len(years))
	for i, year := range years {
		params[i] = river.InsertManyParams{Args: SyncArchivalContractsArgs{FinYear: year}}
	}
	if _, err = river.ClientFromContext[pgx.Tx](ctx).InsertMany(ctx, params); err != nil {
		return fmt.Errorf("insert archival years: %w", err)
	}
	return nil
}

// observeTenders inserts a participant job for every tender a stored page
// refers to.
func (d *dependencies) observeTenders(ctx context.Context, observations []syncpipeline.TenderObservation) error {
	if len(observations) == 0 {
		return nil
	}
	params := make([]river.InsertManyParams, len(observations))
	for i, observation := range observations {
		args := SyncTenderParticipantsArgs{TrdBuyID: observation.TrdBuyID}
		if !observation.ObservedAt.IsZero() {
			updatedAt := observation.ObservedAt.UTC()
			args.SourceUpdatedAt = &updatedAt
		}
		params[i] = river.InsertManyParams{Args: args}
	}
	if _, err := river.ClientFromContext[pgx.Tx](ctx).InsertMany(ctx, params); err != nil {
		return fmt.Errorf("insert tender participant jobs: %w", err)
	}
	return nil
}

type syncArchivalWorker struct {
	river.WorkerDefaults[SyncArchivalContractsArgs]

	deps *dependencies
}

func (w *syncArchivalWorker) Timeout(*river.Job[SyncArchivalContractsArgs]) time.Duration {
	return archivalTimeout
}

func (w *syncArchivalWorker) NextRetry(job *river.Job[SyncArchivalContractsArgs]) time.Time {
	return time.Now().Add(retryBackoff(QueueSync, job.Attempt))
}

func (w *syncArchivalWorker) Work(ctx context.Context, job *river.Job[SyncArchivalContractsArgs]) error {
	done, err := w.deps.contractSync.SyncArchivalYear(ctx, job.Args.FinYear, archivalBudget, w.deps.observeTenders)
	if err != nil {
		return w.deps.alerts.settle(ctx, job.Kind, err)
	}
	if !done {
		// Snoozing does not spend an attempt; the year's progress is saved.
		return river.JobSnooze(time.Second)
	}
	return nil
}

type syncTenderWorker struct {
	river.WorkerDefaults[SyncTenderParticipantsArgs]

	deps *dependencies
}

func (w *syncTenderWorker) Timeout(*river.Job[SyncTenderParticipantsArgs]) time.Duration {
	return tenderTimeout
}

func (w *syncTenderWorker) NextRetry(*river.Job[SyncTenderParticipantsArgs]) time.Time {
	return time.Now().Add(tenderRetry)
}

func (w *syncTenderWorker) Work(ctx context.Context, job *river.Job[SyncTenderParticipantsArgs]) error {
	err := w.deps.contractSync.SyncTenderParticipants(ctx, job.Args.TrdBuyID)
	// A source that asks to wait is not a failure of this tender.
	if after := syncing.ProcurementRetryAfter(err); after > 0 && syncing.IsProcurementRetryable(err) {
		return river.JobSnooze(after)
	}
	// Tenders are many; a final failure of one is not worth an alert. The
	// admin view lists the discarded ones.
	if err != nil && !syncing.IsProcurementRetryable(err) {
		return river.JobCancel(err)
	}
	return err
}
