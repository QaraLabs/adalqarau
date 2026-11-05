package exports

import (
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

var testStagingCleanup = export.UnloadStagingCleanup{UnloadID: 9, Bucket: "exports", Key: ".staging/report"}

func newCleanupService(repo Repository, storage S3) *Service {
	return newTestService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, storage, config.ObjectStorage{}, nil, "")
}

func TestUnloadStagingCleanupRetriesTransientDeleteFailure(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seedStagingCleanup(testStagingCleanup)
	storage := newFakeObjectStore()
	storage.put(testStagingCleanup.Bucket, testStagingCleanup.Key, "partial")
	storage.failDelete = errors.New("temporary object-store failure")
	service := newCleanupService(repo, storage)

	require.NoError(t, service.ReconcileObjects(t.Context()), "a failed delete is retried, not an error")

	record := repo.row(testStagingCleanup.UnloadID).staging
	require.NotNil(t, record, "the record must survive until the object is gone")
	assert.Equal(t, "temporary object-store failure", record.lastError)
	assert.Equal(t, int32(1), record.attempts)
	assert.Equal(t, UnloadStagingCleanupRetryDelay, repo.retryDelay(record.retryAt))

	storage.failDelete = nil
	require.NoError(t, service.ReconcileObjects(t.Context()))
	require.NotNil(t, repo.row(testStagingCleanup.UnloadID).staging, "the retry must wait for its delay")
	assert.Empty(t, storage.deletedKeys())

	repo.advance(UnloadStagingCleanupRetryDelay)
	require.NoError(t, service.ReconcileObjects(t.Context()))
	assert.Nil(t, repo.row(testStagingCleanup.UnloadID).staging)
}

func TestUnloadStagingCleanupCompletesAfterDelete(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seedStagingCleanup(testStagingCleanup)
	storage := newFakeObjectStore()
	storage.put(testStagingCleanup.Bucket, testStagingCleanup.Key, "partial")
	service := newCleanupService(repo, storage)

	require.NoError(t, service.ReconcileObjects(t.Context()))

	_, remains := storage.object(testStagingCleanup.Bucket, testStagingCleanup.Key)
	assert.False(t, remains)
	assert.Nil(t, repo.row(testStagingCleanup.UnloadID).staging)
}

func TestWorkbookFailureIsNotReportedAsAFailedUpload(t *testing.T) {
	t.Parallel()
	repo := newFakeRepository()
	unload := repo.seedClaimed(export.Unload{ID: 42})
	service := newTestService(
		repo, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		newFakeObjectStore(), config.ObjectStorage{}, &fakeTelegram{}, "secret",
	)
	reader, writer := io.Pipe()
	require.NoError(t, writer.CloseWithError(errors.New("analytics is unavailable")))

	err := service.uploadAndCompleteUnload(t.Context(), unload, reader, "report.xlsx")

	require.ErrorContains(t, err, "generate workbook: analytics is unavailable")
}
