package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	ClaimNextUnloadRequest(ctx context.Context, arg db.ClaimNextUnloadRequestParams) (db.ClaimNextUnloadRequestRow, error)
	CompleteUnload(ctx context.Context, arg db.CompleteUnloadParams) error
	CreateUnloadRequest(ctx context.Context, arg db.CreateUnloadRequestParams) (int64, error)
	GetNextUnloadRequest(ctx context.Context, status int32) (db.GetNextUnloadRequestRow, error)
	GetUnloadDownloadURL(ctx context.Context, id int32) (string, error)
	GetUnloadRequestByID(ctx context.Context, id int32) (db.GetUnloadRequestByIDRow, error)
	ListUnloadRequests(ctx context.Context) ([]db.ListUnloadRequestsRow, error)
	ListUnloadRequestsByAuthor(ctx context.Context, author string) ([]db.ListUnloadRequestsByAuthorRow, error)
	NotifyUnloadCreated(ctx context.Context, arg db.NotifyUnloadCreatedParams) error
	UpdateUnloadStatus(ctx context.Context, arg db.UpdateUnloadStatusParams) error
}
