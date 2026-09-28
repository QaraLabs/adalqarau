package syncpipeline

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CheckpointArchivalContractSyncTask(context.Context, db.CheckpointArchivalContractSyncTaskParams) (int64, error)
	CheckpointContractSyncChunk(context.Context, db.CheckpointContractSyncChunkParams) (int64, error)
	ClaimArchivalContractSyncTasks(context.Context, db.ClaimArchivalContractSyncTasksParams) ([]db.ClaimArchivalContractSyncTasksRow, error)
	ClaimContractSyncChunks(context.Context, db.ClaimContractSyncChunksParams) ([]db.ClaimContractSyncChunksRow, error)
	ClaimTenderParticipantSyncJobs(context.Context, db.ClaimTenderParticipantSyncJobsParams) ([]db.ClaimTenderParticipantSyncJobsRow, error)
	CompleteArchivalContractSyncTask(context.Context, db.CompleteArchivalContractSyncTaskParams) (int64, error)
	CompleteContractSyncChunk(context.Context, db.CompleteContractSyncChunkParams) (int64, error)
	ReleaseContractSyncChunk(context.Context, db.ReleaseContractSyncChunkParams) (int64, error)
	CompleteReadyContractSyncRuns(context.Context, db.CompleteReadyContractSyncRunsParams) error
	CompleteTenderParticipantSyncJob(context.Context, db.CompleteTenderParticipantSyncJobParams) (int64, error)
	CreateContractSyncRun(context.Context, db.CreateContractSyncRunParams) (int64, error)
	EnqueueContractSyncChunk(context.Context, db.EnqueueContractSyncChunkParams) error
	EnqueueTenderParticipantSyncJobs(context.Context, db.EnqueueTenderParticipantSyncJobsParams) error
	EnsureArchivalContractSyncTasks(context.Context, db.EnsureArchivalContractSyncTasksParams) error
	FailArchivalContractSyncTask(context.Context, db.FailArchivalContractSyncTaskParams) (int64, error)
	FailContractSyncChunk(context.Context, db.FailContractSyncChunkParams) (int64, error)
	FailTenderParticipantSyncJob(context.Context, db.FailTenderParticipantSyncJobParams) (int64, error)
	HasActiveIncrementalContractSyncRun(context.Context) (bool, error)
	MarkContractSyncRunRunning(context.Context, db.MarkContractSyncRunRunningParams) error
	ReleaseArchivalContractSyncTask(context.Context, db.ReleaseArchivalContractSyncTaskParams) (int64, error)
}
