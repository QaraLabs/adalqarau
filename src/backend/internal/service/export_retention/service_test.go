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
