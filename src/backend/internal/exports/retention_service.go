package exports

import (
	"context"
	"fmt"
)

const RetentionBatchSize = int32(100)

type RetentionObject struct {
	ID     int64
	Bucket string
	Key    string
}

type RetentionRepository interface {
	ListExpiredUnloadObjects(context.Context, int32) ([]RetentionObject, error)
	ClearExpiredUnloadObject(context.Context, RetentionObject) (bool, error)
	ListExpiredCompanyReportObjects(context.Context, int32) ([]RetentionObject, error)
	MarkExpiredCompanyReportDeleted(context.Context, RetentionObject) (bool, error)
	ListQueuedExportObjects(context.Context, int32) ([]RetentionObject, error)
	ClearQueuedExportObject(context.Context, int64) error
}

type RetentionStorage interface {
	DeleteObject(context.Context, string, string) error
}

type RetentionService struct {
	repository RetentionRepository
	storage    RetentionStorage
}

func NewRetentionService(repository RetentionRepository, storage RetentionStorage) *RetentionService {
	return &RetentionService{repository: repository, storage: storage}
}

func (s *RetentionService) DeleteExpired(ctx context.Context) (int64, error) {
	queued, err := s.deleteQueued(ctx)
	if err != nil {
		return queued, fmt.Errorf("delete queued objects: %w", err)
	}

	unloads, err := s.deleteExpiredUnloads(ctx)
	if err != nil {
		return queued, fmt.Errorf("delete expired unloads: %w", err)
	}
	reports, err := s.deleteExpiredCompanyReports(ctx)
	if err != nil {
		return queued + unloads, fmt.Errorf("delete expired company reports: %w", err)
	}
	return queued + unloads + reports, nil
}

func (s *RetentionService) deleteQueued(ctx context.Context) (int64, error) {
	var deleted int64
	for {
		objects, err := s.repository.ListQueuedExportObjects(ctx, RetentionBatchSize)
		if err != nil {
			return deleted, fmt.Errorf("list queued objects: %w", err)
		}
		for _, object := range objects {
			if err = s.storage.DeleteObject(ctx, object.Bucket, object.Key); err != nil {
				return deleted, fmt.Errorf("delete queued object %d: %w", object.ID, err)
			}
			if err = s.repository.ClearQueuedExportObject(ctx, object.ID); err != nil {
				return deleted, fmt.Errorf("clear queued object %d: %w", object.ID, err)
			}
			deleted++
		}
		if len(objects) < int(RetentionBatchSize) {
			return deleted, nil
		}
	}
}

func (s *RetentionService) deleteExpiredUnloads(ctx context.Context) (int64, error) {
	var deleted int64
	for {
		objects, err := s.repository.ListExpiredUnloadObjects(ctx, RetentionBatchSize)
		if err != nil {
			return deleted, fmt.Errorf("list expired unloads: %w", err)
		}
		for _, object := range objects {
			if err = s.storage.DeleteObject(ctx, object.Bucket, object.Key); err != nil {
				return deleted, fmt.Errorf("delete unload object %d: %w", object.ID, err)
			}
			changed, clearErr := s.repository.ClearExpiredUnloadObject(ctx, object)
			if clearErr != nil {
				return deleted, fmt.Errorf("clear unload object %d: %w", object.ID, clearErr)
			}
			if !changed {
				return deleted, fmt.Errorf("clear unload object %d: record changed concurrently", object.ID)
			}
			deleted++
		}
		if len(objects) < int(RetentionBatchSize) {
			return deleted, nil
		}
	}
}

func (s *RetentionService) deleteExpiredCompanyReports(ctx context.Context) (int64, error) {
	var deleted int64
	for {
		objects, err := s.repository.ListExpiredCompanyReportObjects(ctx, RetentionBatchSize)
		if err != nil {
			return deleted, fmt.Errorf("list expired company reports: %w", err)
		}
		for _, object := range objects {
			if err = s.storage.DeleteObject(ctx, object.Bucket, object.Key); err != nil {
				return deleted, fmt.Errorf("delete company report object %d: %w", object.ID, err)
			}
			changed, markErr := s.repository.MarkExpiredCompanyReportDeleted(ctx, object)
			if markErr != nil {
				return deleted, fmt.Errorf("mark company report %d deleted: %w", object.ID, markErr)
			}
			if !changed {
				return deleted, fmt.Errorf("mark company report %d deleted: record changed concurrently", object.ID)
			}
			deleted++
		}
		if len(objects) < int(RetentionBatchSize) {
			return deleted, nil
		}
	}
}
