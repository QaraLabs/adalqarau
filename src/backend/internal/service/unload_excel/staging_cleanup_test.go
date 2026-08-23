package unloadexcel

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/mocks"
)

func TestUnloadStagingCleanupRetriesTransientDeleteFailure(t *testing.T) {
	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	storage := mocks.NewS3Mock(mc)
	cleanup := export.UnloadStagingCleanup{UnloadID: 9, Bucket: "exports", Key: ".staging/report", LeaseToken: "cleanup-token"}
	claims := 0
	repo.ClaimNextUnloadStagingCleanupMock.Set(func(context.Context, string, time.Duration, time.Duration) (export.UnloadStagingCleanup, error) {
		claims++
		if claims == 1 {
			return cleanup, nil
		}
		return export.UnloadStagingCleanup{}, export.ErrNoPendingWork
	})
	deleteErr := errors.New("temporary object-store failure")
	storage.DeleteObjectMock.Expect(t.Context(), cleanup.Bucket, cleanup.Key).Return(deleteErr)
	repo.FailUnloadStagingCleanupMock.Set(func(_ context.Context, got export.UnloadStagingCleanup, worker string, gotErr error, delay time.Duration) error {
		require.Equal(t, cleanup, got)
		require.Equal(t, "worker", worker)
		require.ErrorIs(t, gotErr, deleteErr)
		require.Equal(t, UnloadStagingCleanupRetryDelay, delay)
		return nil
	})

	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, storage, config.ObjectStorage{}, nil, "").WithWorkerID("worker")
	processed, err := service.ProcessUnloadStagingCleanupOnce(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
}

func TestUnloadStagingCleanupCompletesAfterDelete(t *testing.T) {
	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	storage := mocks.NewS3Mock(mc)
	cleanup := export.UnloadStagingCleanup{UnloadID: 9, Bucket: "exports", Key: ".staging/report", LeaseToken: "cleanup-token"}
	claims := 0
	repo.ClaimNextUnloadStagingCleanupMock.Set(func(context.Context, string, time.Duration, time.Duration) (export.UnloadStagingCleanup, error) {
		claims++
		if claims == 1 {
			return cleanup, nil
		}
		return export.UnloadStagingCleanup{}, export.ErrNoPendingWork
	})
	storage.DeleteObjectMock.Expect(t.Context(), cleanup.Bucket, cleanup.Key).Return(nil)
	repo.CompleteUnloadStagingCleanupMock.Expect(t.Context(), cleanup, "worker").Return(nil)

	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, storage, config.ObjectStorage{}, nil, "").WithWorkerID("worker")
	processed, err := service.ProcessUnloadStagingCleanupOnce(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
}
