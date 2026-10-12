package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// Drains work through queues whose state lives in domain tables: contract
// sync chunks, archival tasks, tender participant jobs, and unload requests.
// Those tables keep their own leases, cursors, and retry bookkeeping; a drain
// job only decides when the next batch is claimed.
const (
	DrainContractChunks     = "contract_chunks"
	DrainArchivalTasks      = "archival_tasks"
	DrainTenderParticipants = "tender_participants"
	DrainUnloads            = "unloads"

	// QueueSync and QueueExport keep drains out of the cron job lanes.
	QueueSync   = "sync"
	QueueExport = "export"

	// The sweep finds work that became claimable without a wake-up: a retry
	// whose backoff elapsed, an expired lease, an admin retry or resume.
	drainSweepInterval = time.Minute
	// A drain stops claiming after this long; the next sweep continues the
	// work. It is also the width of a sweep's uniqueness slot.
	drainTimeBox     = 10 * time.Minute
	drainTimeout     = 2 * time.Hour
	drainMaxAttempts = 3
)

// DrainArgs names the domain queue to drain. Sweeps of one queue collapse
// within a slot instead of piling up.
type DrainArgs struct {
	Queue string `json:"queue" river:"unique"`
	// Slot scopes a sweep's uniqueness to one time box. A drain left "running"
	// in River by a crash would otherwise block every later sweep until River
	// rescues it, which takes longer than the longest job timeout.
	Slot int64 `json:"slot,omitempty" river:"unique"`
	// WakeID makes a request-triggered drain distinct from the sweep. Without
	// it a wake-up arriving while a drain finishes its last, empty batch would
	// be collapsed into that drain and the new work would wait for the sweep.
	WakeID string `json:"wake_id,omitempty" river:"unique"`
}

func (DrainArgs) Kind() string { return "drain" }

func (args DrainArgs) InsertOpts() river.InsertOpts {
	queue := QueueSync
	if args.Queue == DrainUnloads {
		queue = QueueExport
	}
	return river.InsertOpts{
		Queue:       queue,
		MaxAttempts: drainMaxAttempts,
		UniqueOpts: river.UniqueOpts{
			ByArgs: true,
			// Completed jobs are left out, or one finished drain would block
			// the next for the whole retention period.
			ByState: []rivertype.JobState{
				rivertype.JobStateAvailable,
				rivertype.JobStatePending,
				rivertype.JobStateRetryable,
				rivertype.JobStateRunning,
				rivertype.JobStateScheduled,
			},
		},
	}
}

// drainFunc claims and processes one batch and reports how many items it handled.
type drainFunc func(context.Context) (int, error)

type drainWorker struct {
	river.WorkerDefaults[DrainArgs]

	drains map[string]drainFunc
	// drained is called after a drain processed at least one item.
	drained func(ctx context.Context, queue string)
}

func (w *drainWorker) Timeout(*river.Job[DrainArgs]) time.Duration { return drainTimeout }

func (w *drainWorker) Work(ctx context.Context, job *river.Job[DrainArgs]) error {
	process, ok := w.drains[job.Args.Queue]
	if !ok {
		return river.JobCancel(fmt.Errorf("unknown drain queue %q", job.Args.Queue))
	}
	deadline := time.Now().Add(drainTimeBox)
	total := 0
	for {
		processed, err := process(ctx)
		total += processed
		if err != nil {
			return fmt.Errorf("drain %s: %w", job.Args.Queue, err)
		}
		if processed == 0 {
			break
		}
		if time.Now().After(deadline) {
			// The next slot's sweep carries on; finishing here keeps at most
			// one waiting and one running drain per queue.
			break
		}
	}
	w.report(ctx, job.Args.Queue, total)
	return nil
}

func (w *drainWorker) report(ctx context.Context, queue string, total int) {
	if total == 0 {
		return
	}
	logger.Info(ctx, "Drain processed work", slog.String("queue", queue), slog.Int("processed", total))
	w.drained(context.WithoutCancel(ctx), queue)
}

func drainSweeps(queues []string) []*river.PeriodicJob {
	sweeps := make([]*river.PeriodicJob, 0, len(queues))
	for _, queue := range queues {
		sweeps = append(sweeps, river.NewPeriodicJob(
			river.PeriodicInterval(drainSweepInterval),
			func() (river.JobArgs, *river.InsertOpts) { return sweepArgs(queue), nil },
			&river.PeriodicJobOpts{ID: "drain_" + queue, RunOnStart: true},
		))
	}
	return sweeps
}

// sweepArgs returns the drain arguments for the current time box.
func sweepArgs(queue string) DrainArgs {
	return DrainArgs{Queue: queue, Slot: time.Now().Unix() / int64(drainTimeBox/time.Second)}
}
