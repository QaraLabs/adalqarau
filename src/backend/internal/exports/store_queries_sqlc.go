package exports

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	ClaimUnloadRequest(ctx context.Context, arg db.ClaimUnloadRequestParams) (db.ClaimUnloadRequestRow, error)
	CheckUnloadLease(ctx context.Context, arg db.CheckUnloadLeaseParams) (int64, error)
	CompleteUnload(ctx context.Context, arg db.CompleteUnloadParams) (int32, error)
	FailUnload(ctx context.Context, arg db.FailUnloadParams) (int32, error)
	FailAbandonedUnloads(ctx context.Context, arg db.FailAbandonedUnloadsParams) ([]int64, error)
	RecordUnloadStagingObject(ctx context.Context, arg db.RecordUnloadStagingObjectParams) (int64, error)
	ClearUnloadStagingObject(ctx context.Context, arg db.ClearUnloadStagingObjectParams) (int64, error)
	NextUnloadStagingCleanup(ctx context.Context, statusInProgress int32) (db.NextUnloadStagingCleanupRow, error)
	FailUnloadStagingCleanup(ctx context.Context, arg db.FailUnloadStagingCleanupParams) (int32, error)
	RecordUnloadPublicationObject(ctx context.Context, arg db.RecordUnloadPublicationObjectParams) (int64, error)
	ClearUnloadPublicationObject(ctx context.Context, arg db.ClearUnloadPublicationObjectParams) (int64, error)
	NextUnloadPublicationCleanup(ctx context.Context, statusInProgress int32) (db.NextUnloadPublicationCleanupRow, error)
	FailUnloadPublicationCleanup(ctx context.Context, arg db.FailUnloadPublicationCleanupParams) (db.FailUnloadPublicationCleanupRow, error)
	GetUnloadCreationNotification(ctx context.Context, id int32) (db.GetUnloadCreationNotificationRow, error)
	CompleteUnloadCreationNotification(ctx context.Context, id int32) (int64, error)
	GetUnloadFailureNotification(ctx context.Context, arg db.GetUnloadFailureNotificationParams) (db.GetUnloadFailureNotificationRow, error)
	CompleteUnloadFailureNotification(ctx context.Context, id int32) (int64, error)
	CreateUnloadRequest(ctx context.Context, arg db.CreateUnloadRequestParams) (int64, error)
	GetUnloadDownloadObject(ctx context.Context, arg db.GetUnloadDownloadObjectParams) (db.GetUnloadDownloadObjectRow, error)
	ListUnloadRequests(ctx context.Context, arg db.ListUnloadRequestsParams) ([]db.ListUnloadRequestsRow, error)
	ListUnloadRequestsByAuthor(ctx context.Context, arg db.ListUnloadRequestsByAuthorParams) ([]db.ListUnloadRequestsByAuthorRow, error)
	UpdateUnloadStatus(ctx context.Context, arg db.UpdateUnloadStatusParams) (int64, error)
}
