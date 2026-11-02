package exports

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type RetentionQueries interface {
	ListExpiredUnloadObjects(context.Context, int32) ([]db.ListExpiredUnloadObjectsRow, error)
	ClearExpiredUnloadObject(context.Context, db.ClearExpiredUnloadObjectParams) (int64, error)
	ListExpiredCompanyReportObjects(context.Context, int32) ([]db.ListExpiredCompanyReportObjectsRow, error)
	MarkExpiredCompanyReportDeleted(context.Context, db.MarkExpiredCompanyReportDeletedParams) (int64, error)
	ListQueuedExportObjects(context.Context, int32) ([]db.ExportObjectCleanupQueue, error)
	ClearQueuedExportObject(context.Context, int64) (int64, error)
}

type RetentionStore struct{ queries RetentionQueries }

func NewRetentionStore(queries RetentionQueries) *RetentionStore {
	return &RetentionStore{queries: queries}
}

func (r *RetentionStore) ListExpiredUnloadObjects(ctx context.Context, batchSize int32) ([]RetentionObject, error) {
	rows, err := r.queries.ListExpiredUnloadObjects(ctx, batchSize)
	if err != nil {
		return nil, fmt.Errorf("export_retention.Repository.ListExpiredUnloadObjects: %w", err)
	}
	objects := make([]RetentionObject, len(rows))
	for i, row := range rows {
		objects[i] = RetentionObject{ID: row.ID, Bucket: *row.OutputBucket, Key: *row.OutputKey}
	}
	return objects, nil
}

func (r *RetentionStore) ClearExpiredUnloadObject(ctx context.Context, object RetentionObject) (bool, error) {
	rows, err := r.queries.ClearExpiredUnloadObject(ctx, db.ClearExpiredUnloadObjectParams{ID: int32(object.ID), Bucket: object.Bucket, Key: object.Key})
	if err != nil {
		return false, fmt.Errorf("export_retention.Repository.ClearExpiredUnloadObject: %w", err)
	}
	return rows == 1, nil
}

func (r *RetentionStore) ListExpiredCompanyReportObjects(ctx context.Context, batchSize int32) ([]RetentionObject, error) {
	rows, err := r.queries.ListExpiredCompanyReportObjects(ctx, batchSize)
	if err != nil {
		return nil, fmt.Errorf("export_retention.Repository.ListExpiredCompanyReportObjects: %w", err)
	}
	objects := make([]RetentionObject, len(rows))
	for i, row := range rows {
		objects[i] = RetentionObject{ID: row.ID, Bucket: row.Bucket, Key: row.ObjectKey}
	}
	return objects, nil
}

func (r *RetentionStore) MarkExpiredCompanyReportDeleted(ctx context.Context, object RetentionObject) (bool, error) {
	rows, err := r.queries.MarkExpiredCompanyReportDeleted(ctx, db.MarkExpiredCompanyReportDeletedParams{ID: object.ID, Bucket: object.Bucket, Key: object.Key})
	if err != nil {
		return false, fmt.Errorf("export_retention.Repository.MarkExpiredCompanyReportDeleted: %w", err)
	}
	return rows == 1, nil
}

func (r *RetentionStore) ListQueuedExportObjects(ctx context.Context, batchSize int32) ([]RetentionObject, error) {
	rows, err := r.queries.ListQueuedExportObjects(ctx, batchSize)
	if err != nil {
		return nil, fmt.Errorf("export_retention.Repository.ListQueuedExportObjects: %w", err)
	}
	objects := make([]RetentionObject, len(rows))
	for i, row := range rows {
		objects[i] = RetentionObject{ID: row.ID, Bucket: row.Bucket, Key: row.ObjectKey}
	}
	return objects, nil
}

func (r *RetentionStore) ClearQueuedExportObject(ctx context.Context, id int64) error {
	if _, err := r.queries.ClearQueuedExportObject(ctx, id); err != nil {
		return fmt.Errorf("export_retention.Repository.ClearQueuedExportObject: %w", err)
	}
	return nil
}
