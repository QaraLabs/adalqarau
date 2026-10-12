package scheduledrun

import (
	"context"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type reconcileQueries struct {
	Queries
	job      db.CronJob
	enqueued *db.EnqueueScheduledRunParams
	recorded *db.RecordMissedCronRunParams
	upserted *db.UpsertCronJobParams
}

func (q *reconcileQueries) GetCronJob(context.Context, string) (db.CronJob, error) {
	return q.job, nil
}

func (q *reconcileQueries) RecordMissedCronRun(
	_ context.Context,
	params db.RecordMissedCronRunParams,
) error {
	q.recorded = &params
	return nil
}

func (q *reconcileQueries) UpsertCronJob(
	_ context.Context,
	params db.UpsertCronJobParams,
) error {
	q.upserted = &params
	return nil
}

func (q *reconcileQueries) EnqueueScheduledRun(
	_ context.Context,
	params db.EnqueueScheduledRunParams,
) error {
	q.enqueued = &params
	return nil
}

func TestReconcileJobSettlesTheOccurrenceMissedDuringDowntime(t *testing.T) {
	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	missed := now.Add(-time.Hour)
	next := now.Add(time.Hour)

	tests := []struct {
		name        string
		catchUp     time.Duration
		wantEnqueue bool
	}{
		{name: "within the catch-up window it still runs", catchUp: 2 * time.Hour, wantEnqueue: true},
		{name: "past the window it is recorded as missed", catchUp: 30 * time.Minute},
		{name: "without a window it is recorded as missed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &reconcileQueries{job: db.CronJob{
				JobName:   "job",
				Enabled:   true,
				NextRunAt: pgtype.Timestamptz{Time: missed, Valid: true},
			}}
			if err := New(queries).ReconcileJob(
				context.Background(), "job", "0 0 * * * *", 3, next, now, tt.catchUp,
			); err != nil {
				t.Fatal(err)
			}
			if tt.wantEnqueue {
				if queries.recorded != nil || queries.enqueued == nil || !queries.enqueued.ScheduledAt.Time.Equal(missed) {
					t.Fatalf("enqueued = %#v, recorded = %#v; want the missed occurrence enqueued", queries.enqueued, queries.recorded)
				}
			} else if queries.enqueued != nil || queries.recorded == nil || !queries.recorded.ScheduledAt.Time.Equal(missed) {
				t.Fatalf("enqueued = %#v, recorded = %#v; want the missed occurrence recorded", queries.enqueued, queries.recorded)
			}
			if queries.upserted == nil || !queries.upserted.Enabled || !queries.upserted.NextRunAt.Time.Equal(next) {
				t.Fatalf("stored job = %#v, want enabled with next run %s", queries.upserted, next)
			}
		})
	}
}
