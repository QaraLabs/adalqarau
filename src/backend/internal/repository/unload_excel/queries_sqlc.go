package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	ClaimNextUnloadCreationNotification(ctx context.Context, arg db.ClaimNextUnloadCreationNotificationParams) (db.ClaimNextUnloadCreationNotificationRow, error)
	ClaimNextUnloadRequest(ctx context.Context, arg db.ClaimNextUnloadRequestParams) (db.ClaimNextUnloadRequestRow, error)
	ClaimUnloadRequestByID(ctx context.Context, arg db.ClaimUnloadRequestByIDParams) (db.ClaimUnloadRequestByIDRow, error)
	CompleteUnloadCreationNotification(ctx context.Context, arg db.CompleteUnloadCreationNotificationParams) (pgtype.Timestamptz, error)
	CompleteUnload(ctx context.Context, arg db.CompleteUnloadParams) (int32, error)
	FailUnload(ctx context.Context, arg db.FailUnloadParams) (int32, error)
	FailUnloadCreationNotification(ctx context.Context, arg db.FailUnloadCreationNotificationParams) (int32, error)
	RenewUnloadLease(ctx context.Context, arg db.RenewUnloadLeaseParams) (int32, error)
	RecordUnloadStagingObject(ctx context.Context, arg db.RecordUnloadStagingObjectParams) (int64, error)
	ClearUnloadStagingObject(ctx context.Context, arg db.ClearUnloadStagingObjectParams) (int64, error)
	ClaimNextUnloadStagingCleanup(ctx context.Context, arg db.ClaimNextUnloadStagingCleanupParams) (db.ClaimNextUnloadStagingCleanupRow, error)
	CompleteUnloadStagingCleanup(ctx context.Context, arg db.CompleteUnloadStagingCleanupParams) (int64, error)
	FailUnloadStagingCleanup(ctx context.Context, arg db.FailUnloadStagingCleanupParams) (int32, error)
	RecordUnloadPublicationObject(ctx context.Context, arg db.RecordUnloadPublicationObjectParams) (int64, error)
	ClearUnloadPublicationObject(ctx context.Context, arg db.ClearUnloadPublicationObjectParams) (int64, error)
	ClaimNextUnloadPublicationCleanup(ctx context.Context, arg db.ClaimNextUnloadPublicationCleanupParams) (db.ClaimNextUnloadPublicationCleanupRow, error)
	CompleteUnloadPublicationCleanup(ctx context.Context, arg db.CompleteUnloadPublicationCleanupParams) (int64, error)
	FailUnloadPublicationCleanup(ctx context.Context, arg db.FailUnloadPublicationCleanupParams) (db.FailUnloadPublicationCleanupRow, error)
	CreateUnloadRequest(ctx context.Context, arg db.CreateUnloadRequestParams) (int64, error)
	GetUnloadDownloadURL(ctx context.Context, arg db.GetUnloadDownloadURLParams) (string, error)
	ListUnloadRequests(ctx context.Context, arg db.ListUnloadRequestsParams) ([]db.ListUnloadRequestsRow, error)
	ListUnloadRequestsByAuthor(ctx context.Context, arg db.ListUnloadRequestsByAuthorParams) ([]db.ListUnloadRequestsByAuthorRow, error)
	LockUnloadForPublication(ctx context.Context, arg db.LockUnloadForPublicationParams) (int64, error)
	NotifyUnloadCreated(ctx context.Context, arg db.NotifyUnloadCreatedParams) error
	UpdateUnloadStatus(ctx context.Context, arg db.UpdateUnloadStatusParams) (int64, error)
	TrackE2ETestObject(ctx context.Context, arg db.TrackE2ETestObjectParams) (int64, error)
	MarkE2ETestObjectUploaded(ctx context.Context, arg db.MarkE2ETestObjectUploadedParams) (int64, error)
}
