package unloadexcel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/mocks"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/require"
)

func TestPublicationCleanupDeletesUncommittedFinalObject(t *testing.T) {
	t.Parallel()
	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	storage := mocks.NewS3Mock(mc)
	cleanup := export.UnloadPublicationCleanup{
		UnloadID: 42, Status: export.UnloadStatusFailed, Bucket: "exports", Key: "report.xlsx",
		PublicationToken: "publication-token", LeaseToken: "cleanup-token",
	}
	claims := 0
	repo.ClaimNextUnloadPublicationCleanupMock.Set(func(context.Context, string, time.Duration, time.Duration) (export.UnloadPublicationCleanup, error) {
		claims++
		if claims == 1 {
			return cleanup, nil
		}
		return export.UnloadPublicationCleanup{}, export.ErrNoPendingWork
	})
	storage.FileExistsMock.Expect(t.Context(), cleanup.Bucket, cleanup.Key).Return(true, nil)
	storage.DeleteObjectMock.Expect(t.Context(), cleanup.Bucket, cleanup.Key).Return(nil)
	repo.CompleteUnloadPublicationCleanupMock.Expect(t.Context(), cleanup, "worker").Return(nil)

	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, storage, config.ObjectStorage{}, nil, "").WithWorkerID("worker")
	processed, err := service.ProcessUnloadPublicationCleanupOnce(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
}

func TestPublicationCleanupCompletesWhenUncommittedFinalObjectIsMissing(t *testing.T) {
	t.Parallel()
	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	storage := mocks.NewS3Mock(mc)
	cleanup := export.UnloadPublicationCleanup{
		UnloadID: 42, Status: export.UnloadStatusFailed, Bucket: "exports", Key: "report.xlsx",
		PublicationToken: "publication-token", LeaseToken: "cleanup-token",
	}
	claims := 0
	repo.ClaimNextUnloadPublicationCleanupMock.Set(func(context.Context, string, time.Duration, time.Duration) (export.UnloadPublicationCleanup, error) {
		claims++
		if claims == 1 {
			return cleanup, nil
		}
		return export.UnloadPublicationCleanup{}, export.ErrNoPendingWork
	})
	storage.FileExistsMock.Expect(t.Context(), cleanup.Bucket, cleanup.Key).Return(false, nil)
	repo.CompleteUnloadPublicationCleanupMock.Expect(t.Context(), cleanup, "worker").Return(nil)

	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, storage, config.ObjectStorage{}, nil, "").WithWorkerID("worker")
	processed, err := service.ProcessUnloadPublicationCleanupOnce(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
}

func TestPublicationCleanupRetainsCommittedFinalObjectAndMarksReconciled(t *testing.T) {
	t.Parallel()
	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	storage := mocks.NewS3Mock(mc)
	cleanup := export.UnloadPublicationCleanup{
		UnloadID: 42, Status: export.UnloadStatusCompleted, Bucket: "exports", Key: "report.xlsx",
		PublicationToken: "publication-token", LeaseToken: "cleanup-token",
	}
	claims := 0
	repo.ClaimNextUnloadPublicationCleanupMock.Set(func(context.Context, string, time.Duration, time.Duration) (export.UnloadPublicationCleanup, error) {
		claims++
		if claims == 1 {
			return cleanup, nil
		}
		return export.UnloadPublicationCleanup{}, export.ErrNoPendingWork
	})
	storage.FileExistsMock.Expect(t.Context(), cleanup.Bucket, cleanup.Key).Return(true, nil)
	repo.CompleteUnloadPublicationCleanupMock.Expect(t.Context(), cleanup, "worker").Return(nil)

	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, storage, config.ObjectStorage{}, nil, "").WithWorkerID("worker")
	processed, err := service.ProcessUnloadPublicationCleanupOnce(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
}

func TestPublicationCleanupRetriesMissingCommittedObject(t *testing.T) {
	t.Parallel()
	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	storage := mocks.NewS3Mock(mc)
	cleanup := export.UnloadPublicationCleanup{
		UnloadID: 42, Status: export.UnloadStatusCompleted, Bucket: "exports", Key: "report.xlsx",
		PublicationToken: "publication-token", LeaseToken: "cleanup-token", Attempts: 4,
	}
	claims := 0
	repo.ClaimNextUnloadPublicationCleanupMock.Set(func(context.Context, string, time.Duration, time.Duration) (export.UnloadPublicationCleanup, error) {
		claims++
		if claims == 1 {
			return cleanup, nil
		}
		return export.UnloadPublicationCleanup{}, export.ErrNoPendingWork
	})
	var telemetry bytes.Buffer
	ctx := logger.WithLogger(t.Context(), slog.New(slog.NewJSONHandler(&telemetry, nil)))
	storage.FileExistsMock.Expect(ctx, cleanup.Bucket, cleanup.Key).Return(false, nil)
	nextRetryAt := time.Date(2026, time.July, 24, 12, 0, 0, 0, time.UTC)
	repo.FailUnloadPublicationCleanupMock.Set(func(_ context.Context, _ export.UnloadPublicationCleanup, _ string, cleanupErr error, retryDelay time.Duration) (export.UnloadPublicationFailure, error) {
		require.ErrorContains(t, cleanupErr, "committed unload publication object is missing")
		require.GreaterOrEqual(t, retryDelay, 4*time.Minute)
		require.LessOrEqual(t, retryDelay, 8*time.Minute)
		return export.UnloadPublicationFailure{Attempts: cleanup.Attempts, NextRetryAt: nextRetryAt}, nil
	})

	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, storage, config.ObjectStorage{}, nil, "").WithWorkerID("worker")
	processed, err := service.ProcessUnloadPublicationCleanupOnce(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, processed)
	var event map[string]any
	require.NoError(t, json.Unmarshal(telemetry.Bytes(), &event))
	require.Equal(t, "unload_publication_reconciliation_failed", event["event"])
	require.Equal(t, "unload_publication_reconciliation_failures_total", event["metric_name"])
	require.Equal(t, float64(42), event["unload_id"])
	require.Equal(t, float64(cleanup.Attempts), event["attempt_count"])
	require.Equal(t, nextRetryAt.Format(time.RFC3339), event["next_retry_at"])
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
	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	storage := mocks.NewS3Mock(mc)
	cleanup := export.UnloadPublicationCleanup{
		UnloadID: 42, Status: export.UnloadStatusCompleted, Bucket: "exports", Key: "report.xlsx",
		PublicationToken: "publication-token", LeaseToken: "cleanup-token",
	}
	returnCleanup := true
	repo.ClaimNextUnloadPublicationCleanupMock.Set(func(context.Context, string, time.Duration, time.Duration) (export.UnloadPublicationCleanup, error) {
		if returnCleanup {
			returnCleanup = false
			return cleanup, nil
		}
		returnCleanup = true
		return export.UnloadPublicationCleanup{}, export.ErrNoPendingWork
	})
	inspectionErr := errors.New("injected object store outage")
	storage.FileExistsMock.Set(func(context.Context, string, string) (bool, error) {
		return false, inspectionErr
	})
	failures := 0
	repo.FailUnloadPublicationCleanupMock.Set(func(_ context.Context, actual export.UnloadPublicationCleanup, workerID string, cleanupErr error, retryDelay time.Duration) (export.UnloadPublicationFailure, error) {
		require.Equal(t, cleanup, actual)
		require.Equal(t, "worker", workerID)
		require.ErrorIs(t, cleanupErr, inspectionErr)
		require.GreaterOrEqual(t, retryDelay, UnloadPublicationCleanupRetryDelay/2)
		require.LessOrEqual(t, retryDelay, UnloadPublicationCleanupRetryDelay)
		failures++
		return export.UnloadPublicationFailure{Attempts: cleanup.Attempts, NextRetryAt: time.Now().Add(retryDelay)}, nil
	})

	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, storage, config.ObjectStorage{}, nil, "").WithWorkerID("worker")
	const stagingLifecycleWindow = 24 * time.Hour
	attempts := int(stagingLifecycleWindow/UnloadPublicationCleanupRetryDelay) + 2
	for range attempts {
		processed, err := service.ProcessUnloadPublicationCleanupOnce(t.Context())
		require.NoError(t, err)
		require.Equal(t, 1, processed)
	}
	require.Equal(t, attempts, failures)
}
