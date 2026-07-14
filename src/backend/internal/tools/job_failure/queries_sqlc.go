package jobfailure

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CleanupOldJobFailureRecords(ctx context.Context, olderThan pgtype.Timestamptz) (int64, error)
	GetJobFailureRecord(ctx context.Context, jobName string) (db.JobFailure, error)
	IsJobDeadLettered(ctx context.Context, jobName string) (bool, error)
	ListDeadLetteredJobs(ctx context.Context) ([]db.JobFailure, error)
	ListJobFailures(ctx context.Context) ([]db.JobFailure, error)
	MarkJobDeadLettered(ctx context.Context, arg db.MarkJobDeadLetteredParams) error
	RecordJobFailure(ctx context.Context, arg db.RecordJobFailureParams) (db.JobFailure, error)
	ResetJobFailure(ctx context.Context, arg db.ResetJobFailureParams) error
}
