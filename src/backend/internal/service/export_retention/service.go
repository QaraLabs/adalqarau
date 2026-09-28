package exportretention

import (
	"context"
	"fmt"
)

const BatchSize = int32(100)

type Object struct {
	ID     int64
	Bucket string
	Key    string
}

type Repository interface {
	ListExpiredUnloadObjects(context.Context, int32) ([]Object, error)
	ClearExpiredUnloadObject(context.Context, Object) (bool, error)
	ListExpiredCompanyReportObjects(context.Context, int32) ([]Object, error)
	MarkExpiredCompanyReportDeleted(context.Context, Object) (bool, error)
	ListQueuedExportObjects(context.Context, int32) ([]Object, error)
	ClearQueuedExportObject(context.Context, int64) error
}

type Storage interface {
	DeleteObject(context.Context, string, string) error
}

type Service struct {
	repository Repository
	storage    Storage
}

func New(repository Repository, storage Storage) *Service {
	return &Service{repository: repository, storage: storage}
}

func (s *Service) DeleteExpired(ctx context.Context) (int64, error) {
	const op = "export_retention.Service.DeleteExpired"
	queued, err := s.deleteQueued(ctx)
	if err != nil {
		return queued, fmt.Errorf("%s: %w", op, err)
	}

	unloads, err := s.deleteExpiredUnloads(ctx)
	if err != nil {
		return queued, fmt.Errorf("%s: %w", op, err)
	}
	reports, err := s.deleteExpiredCompanyReports(ctx)
	if err != nil {
		return queued + unloads, fmt.Errorf("%s: %w", op, err)
	}
	return queued + unloads + reports, nil
}

func (s *Service) deleteQueued(ctx context.Context) (int64, error) {
	var deleted int64
	for {
		objects, err := s.repository.ListQueuedExportObjects(ctx, BatchSize)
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
		if len(objects) < int(BatchSize) {
			return deleted, nil
		}
	}
}

func (s *Service) deleteExpiredUnloads(ctx context.Context) (int64, error) {
	var deleted int64
	for {
		objects, err := s.repository.ListExpiredUnloadObjects(ctx, BatchSize)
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
		if len(objects) < int(BatchSize) {
			return deleted, nil
		}
	}
}

func (s *Service) deleteExpiredCompanyReports(ctx context.Context) (int64, error) {
	var deleted int64
	for {
		objects, err := s.repository.ListExpiredCompanyReportObjects(ctx, BatchSize)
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
		if len(objects) < int(BatchSize) {
			return deleted, nil
		}
	}
}
