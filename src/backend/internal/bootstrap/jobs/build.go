package jobs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	buildanalytics "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/build_analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/version"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// stepWait is how often a build waiting for that night's reference prices
// checks again.
const stepWait = 5 * time.Minute

// buildOutput is what a build records on its job. The next nightly build
// compares fingerprints to skip a night with unchanged inputs.
type buildOutput struct {
	Fingerprint string `json:"fingerprint"`
	Skipped     bool   `json:"skipped,omitempty"`
}

type buildWorker struct {
	river.WorkerDefaults[BuildAnalyticsArgs]

	deps *dependencies
	job  scheduledJob
}

func (w *buildWorker) Timeout(*river.Job[BuildAnalyticsArgs]) time.Duration {
	return jobTimeout(w.job.config)
}

func (w *buildWorker) NextRetry(job *river.Job[BuildAnalyticsArgs]) time.Time {
	return time.Now().Add(retryBackoff(w.job.queue, job.Attempt))
}

func (w *buildWorker) Work(ctx context.Context, job *river.Job[BuildAnalyticsArgs]) error {
	d := w.deps
	client := river.ClientFromContext[pgx.Tx](ctx)

	// The reference prices of the night are part of the build's input. Once
	// their job finished, or failed for good, the build goes ahead.
	collecting, err := client.JobList(ctx, river.NewJobListParams().
		Kinds(KindCollectEnstruPrices).States(activeStates...).First(1))
	if err != nil {
		return fmt.Errorf("check reference price collection: %w", err)
	}
	if len(collecting.Jobs) > 0 {
		return river.JobSnooze(stepWait)
	}

	fingerprint, err := w.fingerprint(ctx, job.Args.Occurrence)
	if err != nil {
		return err
	}
	if job.Args.Nightly {
		last, lastErr := lastBuildFingerprint(ctx, client)
		if lastErr != nil {
			return lastErr
		}
		if last == fingerprint {
			d.logger.InfoContext(ctx, "Analytics build skipped: inputs unchanged")
			return river.RecordOutput(ctx, buildOutput{Fingerprint: fingerprint, Skipped: true})
		}
	}

	if err = buildanalytics.Run(ctx, d.cfg, d.analytics, d.businessConfig(), job.Args.Occurrence); err != nil {
		return err
	}
	// The API caches indicator reads for an hour; a published build replaces
	// what they show.
	reads := cache.New(d.logger, postgreskv.NewClient(d.queries))
	for _, name := range cache.IndicatorNamespaces {
		reads.InvalidateIndicator(ctx, name)
	}
	d.logger.InfoContext(ctx, "Analytics build published",
		slog.String("build", buildanalytics.BuildID(job.Args.Occurrence)))
	return river.RecordOutput(ctx, buildOutput{Fingerprint: fingerprint})
}

// fingerprint identifies everything a build reads: the code revision, the
// ingested data generation, and the business configuration. Every write of
// ingestion, reference prices included, bumps the generation.
//
// The ISO week is part of it so a build recomputes at least weekly even when
// nothing was ingested. That bounds the drift of calculations that depend on
// the current date.
func (w *buildWorker) fingerprint(ctx context.Context, occurrence time.Time) (string, error) {
	state, err := w.deps.queries.GetAnalysisInputState(ctx)
	if err != nil {
		return "", fmt.Errorf("get analysis input state: %w", err)
	}
	year, week := occurrence.UTC().ISOWeek()
	sum := sha256.Sum256(fmt.Appendf(nil, "%s|%s|%d|%s|%d-W%02d",
		KindBuildAnalytics, version.Commit, state.Generation, state.ConfigHash, year, week))
	return hex.EncodeToString(sum[:]), nil
}

// lastBuildFingerprint returns the fingerprint of the latest finished build,
// or an empty string when none is retained.
func lastBuildFingerprint(ctx context.Context, client *river.Client[pgx.Tx]) (string, error) {
	finished, err := client.JobList(ctx, river.NewJobListParams().
		Kinds(KindBuildAnalytics).
		States(rivertype.JobStateCompleted).
		OrderBy(river.JobListOrderByFinalizedAt, river.SortOrderDesc).
		First(1))
	if err != nil {
		return "", fmt.Errorf("list finished builds: %w", err)
	}
	if len(finished.Jobs) == 0 || len(finished.Jobs[0].Output()) == 0 {
		return "", nil
	}
	var output buildOutput
	if err = json.Unmarshal(finished.Jobs[0].Output(), &output); err != nil {
		return "", fmt.Errorf("read build output: %w", err)
	}
	return output.Fingerprint, nil
}
