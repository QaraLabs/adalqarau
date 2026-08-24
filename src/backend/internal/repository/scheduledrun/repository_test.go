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

func TestReconcileJobRecordsOneMissedOccurrenceAndOneFuture(t *testing.T) {
	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	missed := now.Add(-time.Hour)
	next := now.Add(time.Hour)
	queries := &reconcileQueries{job: db.CronJob{
		JobName:   "job",
		Enabled:   true,
		NextRunAt: pgtype.Timestamptz{Time: missed, Valid: true},
	}}
	schedule := "0 0 * * * *"
	if err := New(queries).ReconcileJob(
		context.Background(), "job", &schedule, true, 3, next, now,
	); err != nil {
		t.Fatal(err)
	}
	if queries.recorded == nil || !queries.recorded.ScheduledAt.Time.Equal(missed) {
		t.Fatalf("missed occurrence = %#v, want %s", queries.recorded, missed)
	}
	if queries.upserted == nil || !queries.upserted.NextRunAt.Time.Equal(next) {
		t.Fatalf("next occurrence = %#v, want %s", queries.upserted, next)
	}
}
