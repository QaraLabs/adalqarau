package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/samber/lo"
)

type Unload struct {
	ID        int64
	Author    string
	Status    int32
	Indicator int32
	URL       string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type StorageObject struct {
	Bucket    string
	ObjectKey string
}

func (r *Repository) GetUnloadByID(ctx context.Context, unloadID int64) (*Unload, error) {
	const op = "admin.Repository.GetUnloadByID"

	row, err := r.queries.GetAdminUnloadByID(ctx, unloadID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Unload{ID: row.ID, URL: row.Url}, nil
}

func (r *Repository) DeleteUnloadByID(ctx context.Context, unloadID int64) error {
	const op = "admin.Repository.DeleteUnloadByID"

	if _, err := r.queries.DeleteAdminUnloadByID(ctx, unloadID); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) ListUnloadURLs(ctx context.Context) ([]string, error) {
	const op = "admin.Repository.ListUnloadURLs"

	urls, err := r.queries.ListAdminUnloadURLs(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: query unload urls: %w", op, err)
	}

	return urls, nil
}

func (r *Repository) ListCompanyReportStorageObjects(ctx context.Context) ([]StorageObject, error) {
	const op = "admin.Repository.ListCompanyReportStorageObjects"

	rows, err := r.queries.ListCompanyReportStorageObjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: query report objects: %w", op, err)
	}

	return lo.Map(rows, func(row db.ListCompanyReportStorageObjectsRow, _ int) StorageObject {
		return StorageObject{Bucket: row.Bucket, ObjectKey: row.ObjectKey}
	}), nil
}

func (r *Repository) TruncateExportsTables(ctx context.Context) error {
	const op = "admin.Repository.TruncateExportsTables"

	if err := r.queries.TruncateExportTables(ctx); err != nil {
		return fmt.Errorf("%s: truncate export tables: %w", op, err)
	}

	return nil
}
