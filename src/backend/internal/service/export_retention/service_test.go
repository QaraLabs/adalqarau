package exportretention

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type repositoryStub struct {
	unloads, reports []Object
	cleared, marked  []Object
	queued           []Object
	clearedQueued    []int64
}

func (r *repositoryStub) ListQueuedExportObjects(context.Context, int32) ([]Object, error) {
	return r.queued, nil
}
func (r *repositoryStub) ClearQueuedExportObject(_ context.Context, id int64) error {
	r.clearedQueued = append(r.clearedQueued, id)
	for i, object := range r.queued {
		if object.ID == id {
			r.queued = append(r.queued[:i], r.queued[i+1:]...)
			break
		}
	}
	return nil
}

func (r *repositoryStub) ListExpiredUnloadObjects(context.Context, int32) ([]Object, error) {
	objects := r.unloads
	r.unloads = nil
	return objects, nil
}
func (r *repositoryStub) ClearExpiredUnloadObject(_ context.Context, object Object) (bool, error) {
	r.cleared = append(r.cleared, object)
	return true, nil
}
func (r *repositoryStub) ListExpiredCompanyReportObjects(context.Context, int32) ([]Object, error) {
	objects := r.reports
	r.reports = nil
	return objects, nil
}
func (r *repositoryStub) MarkExpiredCompanyReportDeleted(_ context.Context, object Object) (bool, error) {
	r.marked = append(r.marked, object)
	return true, nil
}

type storageStub struct {
	deleted []Object
	err     error
}

func (s *storageStub) DeleteObject(_ context.Context, bucket, key string) error {
	if s.err != nil {
		return s.err
	}
	s.deleted = append(s.deleted, Object{Bucket: bucket, Key: key})
	return nil
}

func TestDeleteExpiredDeletesObjectsBeforeFinalizingMetadata(t *testing.T) {
	repository := &repositoryStub{
		unloads: []Object{{ID: 1, Bucket: "exports", Key: "unload.xlsx"}},
		reports: []Object{{ID: 2, Bucket: "exports", Key: "report.docx"}},
	}
	storage := &storageStub{}

	deleted, err := New(repository, storage).DeleteExpired(t.Context())

	require.NoError(t, err)
	require.Equal(t, int64(2), deleted)
	require.Len(t, repository.cleared, 1)
	require.Len(t, repository.marked, 1)
	require.Equal(t, []Object{{Bucket: "exports", Key: "unload.xlsx"}, {Bucket: "exports", Key: "report.docx"}}, storage.deleted)
}

func TestDeleteExpiredKeepsMetadataForDurableRetryWhenStorageFails(t *testing.T) {
	repository := &repositoryStub{unloads: []Object{{ID: 1, Bucket: "exports", Key: "unload.xlsx"}}}
	storageErr := errors.New("storage unavailable")

	deleted, err := New(repository, &storageStub{err: storageErr}).DeleteExpired(t.Context())

	require.ErrorIs(t, err, storageErr)
	require.Zero(t, deleted)
	require.Empty(t, repository.cleared)
}

func TestDeleteExpiredRetriesQueuedAdminDeletes(t *testing.T) {
	repository := &repositoryStub{queued: []Object{{ID: 3, Bucket: "exports", Key: "deleted.xlsx"}}}
	failed := &storageStub{err: errors.New("storage unavailable")}
	_, err := New(repository, failed).DeleteExpired(t.Context())
	require.Error(t, err)
	require.Len(t, repository.queued, 1)

	deleted, err := New(repository, &storageStub{}).DeleteExpired(t.Context())
	require.NoError(t, err)
	require.Equal(t, int64(1), deleted)
	require.Empty(t, repository.queued)
	require.Equal(t, []int64{3}, repository.clearedQueued)
}
