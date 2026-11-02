package exports

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testPublicationCleanup(status export.Status) export.UnloadPublicationCleanup {
	return export.UnloadPublicationCleanup{
		UnloadID: 42, Status: status, Bucket: "exports", Key: "report.xlsx", PublicationToken: "publication-token",
	}
}

func TestPublicationCleanupDeletesUncommittedFinalObject(t *testing.T) {
	t.Parallel()
	cleanup := testPublicationCleanup(export.UnloadStatusFailed)
	repo := newFakeRepository()
	repo.seedPublicationCleanup(cleanup, 0)
	storage := newFakeObjectStore()
	storage.put(cleanup.Bucket, cleanup.Key, "uncommitted")

	processed, err := newCleanupService(repo, storage).ProcessUnloadPublicationCleanupOnce(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, processed)
	_, remains := storage.object(cleanup.Bucket, cleanup.Key)
	assert.False(t, remains)
	assert.Nil(t, repo.row(cleanup.UnloadID).publication)
}

func TestPublicationCleanupCompletesWhenUncommittedFinalObjectIsMissing(t *testing.T) {
	t.Parallel()
	cleanup := testPublicationCleanup(export.UnloadStatusFailed)
	repo := newFakeRepository()
	repo.seedPublicationCleanup(cleanup, 0)
	storage := newFakeObjectStore()

	processed, err := newCleanupService(repo, storage).ProcessUnloadPublicationCleanupOnce(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, processed)
	assert.Empty(t, storage.deletedKeys())
	assert.Nil(t, repo.row(cleanup.UnloadID).publication)
}

func TestPublicationCleanupRetainsCommittedFinalObjectAndMarksReconciled(t *testing.T) {
	t.Parallel()
	cleanup := testPublicationCleanup(export.UnloadStatusCompleted)
	repo := newFakeRepository()
	repo.seedPublicationCleanup(cleanup, 0)
	storage := newFakeObjectStore()
	storage.put(cleanup.Bucket, cleanup.Key, "committed")

	processed, err := newCleanupService(repo, storage).ProcessUnloadPublicationCleanupOnce(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, processed)
	content, remains := storage.object(cleanup.Bucket, cleanup.Key)
	require.True(t, remains)
	assert.Equal(t, "committed", content)
	assert.Nil(t, repo.row(cleanup.UnloadID).publication)
}

func TestPublicationCleanupRetriesMissingCommittedObject(t *testing.T) {
	t.Parallel()
	cleanup := testPublicationCleanup(export.UnloadStatusCompleted)
	repo := newFakeRepository()
	repo.seedPublicationCleanup(cleanup, 3)
	var telemetry bytes.Buffer

	service := newCleanupService(repo, newFakeObjectStore())
	service.logger = slog.New(slog.NewJSONHandler(&telemetry, nil))
	processed, err := service.ProcessUnloadPublicationCleanupOnce(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, processed)

	record := repo.row(cleanup.UnloadID).publication
	require.NotNil(t, record)
	require.Contains(t, record.lastError, "committed unload publication object is missing")
	retryDelay := repo.retryDelay(record.retryAt)
	require.GreaterOrEqual(t, retryDelay, 4*time.Minute)
	require.LessOrEqual(t, retryDelay, 8*time.Minute)

	var event map[string]any
	require.NoError(t, json.Unmarshal(telemetry.Bytes(), &event))
	require.Equal(t, "unload_publication_reconciliation_failed", event["event"])
	require.Equal(t, "unload_publication_reconciliation_failures_total", event["metric_name"])
	require.Equal(t, float64(42), event["unload_id"])
	require.Equal(t, float64(record.attempts), event["attempt_count"])
	loggedRetryAt, isText := event["next_retry_at"].(string)
	require.True(t, isText)
	nextRetryAt, err := time.Parse(time.RFC3339Nano, loggedRetryAt)
	require.NoError(t, err)
	require.True(t, record.retryAt.Equal(nextRetryAt))
	require.NotEmpty(t, event["object_id"])
	require.NotContains(t, telemetry.String(), cleanup.Bucket)
	require.NotContains(t, telemetry.String(), cleanup.Key)
	require.NotContains(t, telemetry.String(), "committed unload publication object is missing")
}

func TestPublicationCleanupRetryDelayIsExponentialJitteredAndCapped(t *testing.T) {
	t.Parallel()
	cases := []struct {
		attempt int32
		min     time.Duration
		max     time.Duration
	}{
		{attempt: 1, min: 30 * time.Second, max: time.Minute},
		{attempt: 2, min: time.Minute, max: 2 * time.Minute},
		{attempt: 4, min: 4 * time.Minute, max: 8 * time.Minute},
		{attempt: 100, min: 30 * time.Minute, max: time.Hour},
	}
	for _, testCase := range cases {
		delay := unloadPublicationCleanupRetryDelay(testCase.attempt)
		require.GreaterOrEqual(t, delay, testCase.min)
		require.LessOrEqual(t, delay, testCase.max)
	}
}

func TestCommittedPublicationReconciliationRetriesBeyondStagingLifecycleWindowWithoutDeleting(t *testing.T) {
	t.Parallel()
	cleanup := testPublicationCleanup(export.UnloadStatusCompleted)
	repo := newFakeRepository()
	repo.seedPublicationCleanup(cleanup, 0)
	storage := newFakeObjectStore()
	storage.put(cleanup.Bucket, cleanup.Key, "committed")
	inspectionErr := errors.New("injected object store outage")
	storage.failExists = inspectionErr
	service := newCleanupService(repo, storage)

	const stagingLifecycleWindow = 24 * time.Hour
	attempts := int(stagingLifecycleWindow/UnloadPublicationCleanupRetryDelay) + 2
	for attempt := range attempts {
		processed, err := service.ProcessUnloadPublicationCleanupOnce(t.Context())
		require.NoError(t, err)
		require.Equal(t, 1, processed)

		record := repo.row(cleanup.UnloadID).publication
		require.NotNil(t, record, "a committed publication must stay tracked until it is confirmed")
		require.Contains(t, record.lastError, inspectionErr.Error())
		retryDelay := repo.retryDelay(record.retryAt)
		require.LessOrEqual(t, retryDelay, UnloadPublicationCleanupMaxRetryDelay)
		if attempt == 0 {
			require.GreaterOrEqual(t, retryDelay, UnloadPublicationCleanupRetryDelay/2)
			require.LessOrEqual(t, retryDelay, UnloadPublicationCleanupRetryDelay)
		}
		repo.advance(retryDelay)
	}

	require.Equal(t, int32(attempts), repo.row(cleanup.UnloadID).publication.attempts)
	require.Empty(t, storage.deletedKeys())
	_, remains := storage.object(cleanup.Bucket, cleanup.Key)
	require.True(t, remains)
}
