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
	CreateUnloadRequest(ctx context.Context, arg db.CreateUnloadRequestParams) (int64, error)
	GetUnloadDownloadURL(ctx context.Context, id int32) (string, error)
	ListUnloadRequests(ctx context.Context) ([]db.ListUnloadRequestsRow, error)
	ListUnloadRequestsByAuthor(ctx context.Context, author string) ([]db.ListUnloadRequestsByAuthorRow, error)
	NotifyUnloadCreated(ctx context.Context, arg db.NotifyUnloadCreatedParams) error
	UpdateUnloadStatus(ctx context.Context, arg db.UpdateUnloadStatusParams) error
	TrackE2ETestObject(ctx context.Context, arg db.TrackE2ETestObjectParams) (int64, error)
	MarkE2ETestObjectUploaded(ctx context.Context, arg db.MarkE2ETestObjectUploadedParams) (int64, error)
}
