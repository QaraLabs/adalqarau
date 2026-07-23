package syncpipeline

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CheckpointArchivalContractSyncTask(ctx context.Context, arg db.CheckpointArchivalContractSyncTaskParams) (int64, error)
	CheckpointContractSyncChunk(ctx context.Context, arg db.CheckpointContractSyncChunkParams) (int64, error)
	ClaimArchivalContractSyncTasks(ctx context.Context, arg db.ClaimArchivalContractSyncTasksParams) ([]db.ClaimArchivalContractSyncTasksRow, error)
	ClaimContractSyncChunks(ctx context.Context, arg db.ClaimContractSyncChunksParams) ([]db.ClaimContractSyncChunksRow, error)
	ClaimTenderParticipantSyncJobs(ctx context.Context, arg db.ClaimTenderParticipantSyncJobsParams) ([]db.ClaimTenderParticipantSyncJobsRow, error)
	CompleteArchivalContractSyncTask(ctx context.Context, arg db.CompleteArchivalContractSyncTaskParams) (int64, error)
	CompleteContractSyncChunk(ctx context.Context, arg db.CompleteContractSyncChunkParams) (int64, error)
	CompleteReadyContractSyncRuns(ctx context.Context, arg db.CompleteReadyContractSyncRunsParams) ([]db.CompleteReadyContractSyncRunsRow, error)
	CompleteTenderParticipantSyncJob(ctx context.Context, arg db.CompleteTenderParticipantSyncJobParams) (int64, error)
	CreateContractSyncRun(ctx context.Context, arg db.CreateContractSyncRunParams) (int64, error)
	EnqueueContractSyncChunk(ctx context.Context, arg db.EnqueueContractSyncChunkParams) error
	EnqueueTenderParticipantSyncJobs(ctx context.Context, arg db.EnqueueTenderParticipantSyncJobsParams) error
	EnsureArchivalContractSyncTasks(ctx context.Context, arg db.EnsureArchivalContractSyncTasksParams) error
	FailArchivalContractSyncTask(ctx context.Context, arg db.FailArchivalContractSyncTaskParams) (int64, error)
	FailContractSyncChunk(ctx context.Context, arg db.FailContractSyncChunkParams) (int64, error)
	FailTenderParticipantSyncJob(ctx context.Context, arg db.FailTenderParticipantSyncJobParams) (int64, error)
	GetLastSyncTime(ctx context.Context, entityType string) (pgtype.Timestamptz, error)
	MarkContractSyncRunRunning(ctx context.Context, arg db.MarkContractSyncRunRunningParams) error
	ReleaseArchivalContractSyncTask(ctx context.Context, arg db.ReleaseArchivalContractSyncTaskParams) (int64, error)
}
