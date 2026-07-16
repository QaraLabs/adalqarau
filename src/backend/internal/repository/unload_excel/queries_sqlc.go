package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	ClaimNextUnloadRequest(ctx context.Context, arg db.ClaimNextUnloadRequestParams) (db.ClaimNextUnloadRequestRow, error)
	ClaimUnloadRequestByID(ctx context.Context, arg db.ClaimUnloadRequestByIDParams) (db.ClaimUnloadRequestByIDRow, error)
	CompleteUnload(ctx context.Context, arg db.CompleteUnloadParams) (int32, error)
	FailUnload(ctx context.Context, arg db.FailUnloadParams) (int32, error)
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
