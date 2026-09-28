package exportretention

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	exportretentionservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/export_retention"
)

type Queries interface {
	ListExpiredUnloadObjects(context.Context, int32) ([]db.ListExpiredUnloadObjectsRow, error)
	ClearExpiredUnloadObject(context.Context, db.ClearExpiredUnloadObjectParams) (int64, error)
	ListExpiredCompanyReportObjects(context.Context, int32) ([]db.ListExpiredCompanyReportObjectsRow, error)
	MarkExpiredCompanyReportDeleted(context.Context, db.MarkExpiredCompanyReportDeletedParams) (int64, error)
	ListQueuedExportObjects(context.Context, int32) ([]db.ExportObjectCleanupQueue, error)
	ClearQueuedExportObject(context.Context, int64) (int64, error)
}

type Repository struct{ queries Queries }

func New(queries Queries) *Repository { return &Repository{queries: queries} }

func (r *Repository) ListExpiredUnloadObjects(ctx context.Context, batchSize int32) ([]exportretentionservice.Object, error) {
	rows, err := r.queries.ListExpiredUnloadObjects(ctx, batchSize)
	if err != nil {
		return nil, fmt.Errorf("export_retention.Repository.ListExpiredUnloadObjects: %w", err)
	}
	objects := make([]exportretentionservice.Object, len(rows))
	for i, row := range rows {
		objects[i] = exportretentionservice.Object{ID: row.ID, Bucket: *row.OutputBucket, Key: *row.OutputKey}
	}
	return objects, nil
}

func (r *Repository) ClearExpiredUnloadObject(ctx context.Context, object exportretentionservice.Object) (bool, error) {
	rows, err := r.queries.ClearExpiredUnloadObject(ctx, db.ClearExpiredUnloadObjectParams{ID: int32(object.ID), Bucket: object.Bucket, Key: object.Key})
	if err != nil {
		return false, fmt.Errorf("export_retention.Repository.ClearExpiredUnloadObject: %w", err)
	}
	return rows == 1, nil
}

func (r *Repository) ListExpiredCompanyReportObjects(ctx context.Context, batchSize int32) ([]exportretentionservice.Object, error) {
	rows, err := r.queries.ListExpiredCompanyReportObjects(ctx, batchSize)
	if err != nil {
		return nil, fmt.Errorf("export_retention.Repository.ListExpiredCompanyReportObjects: %w", err)
	}
	objects := make([]exportretentionservice.Object, len(rows))
	for i, row := range rows {
		objects[i] = exportretentionservice.Object{ID: row.ID, Bucket: row.Bucket, Key: row.ObjectKey}
	}
	return objects, nil
}

func (r *Repository) MarkExpiredCompanyReportDeleted(ctx context.Context, object exportretentionservice.Object) (bool, error) {
	rows, err := r.queries.MarkExpiredCompanyReportDeleted(ctx, db.MarkExpiredCompanyReportDeletedParams{ID: object.ID, Bucket: object.Bucket, Key: object.Key})
	if err != nil {
		return false, fmt.Errorf("export_retention.Repository.MarkExpiredCompanyReportDeleted: %w", err)
	}
	return rows == 1, nil
}

func (r *Repository) ListQueuedExportObjects(ctx context.Context, batchSize int32) ([]exportretentionservice.Object, error) {
	rows, err := r.queries.ListQueuedExportObjects(ctx, batchSize)
	if err != nil {
		return nil, fmt.Errorf("export_retention.Repository.ListQueuedExportObjects: %w", err)
	}
	objects := make([]exportretentionservice.Object, len(rows))
	for i, row := range rows {
		objects[i] = exportretentionservice.Object{ID: row.ID, Bucket: row.Bucket, Key: row.ObjectKey}
	}
	return objects, nil
}

func (r *Repository) ClearQueuedExportObject(ctx context.Context, id int64) error {
	if _, err := r.queries.ClearQueuedExportObject(ctx, id); err != nil {
		return fmt.Errorf("export_retention.Repository.ClearQueuedExportObject: %w", err)
	}
	return nil
}
