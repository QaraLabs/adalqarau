package unloadexcel_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_GetDownloadURL(t *testing.T) {
	t.Parallel()

	t.Run("forwards the exact context and unload ID and returns the URL", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		const unloadID int64 = 123
		const expectedURL = "https://s3.example.com/bucket/file123.xlsx"

		service := newDownloadURLService(t, func(gotCtx context.Context, gotID int64, _ export.AccessScope) (export.StorageObject, error) {
			assert.Same(t, ctx, gotCtx)
			assert.Equal(t, unloadID, gotID)
			return export.StorageObject{Bucket: "bucket", Key: "file123.xlsx", ExpiresAt: time.Now().Add(time.Hour)}, nil
		})

		url, err := service.GetDownloadURL(ctx, unloadID, export.AccessScope{})

		require.NoError(t, err)
		assert.Equal(t, expectedURL, url)
	})

	t.Run("wraps repository errors and returns an empty URL", func(t *testing.T) {
		t.Parallel()

		repositoryErr := errors.New("repository unavailable")
		service := newDownloadURLService(t, func(context.Context, int64, export.AccessScope) (export.StorageObject, error) {
			return export.StorageObject{}, repositoryErr
		})

		url, err := service.GetDownloadURL(t.Context(), 456, export.AccessScope{})

		require.Error(t, err)
		assert.ErrorIs(t, err, repositoryErr)
		assert.ErrorContains(t, err, "unload_excel.Service.GetDownloadURL")
		assert.Empty(t, url)
	})

	t.Run("forwards a cancelled context", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		service := newDownloadURLService(t, func(gotCtx context.Context, gotID int64, _ export.AccessScope) (export.StorageObject, error) {
			assert.Same(t, ctx, gotCtx)
			assert.Equal(t, int64(789), gotID)
			assert.ErrorIs(t, gotCtx.Err(), context.Canceled)
			return export.StorageObject{}, gotCtx.Err()
		})

		url, err := service.GetDownloadURL(ctx, 789, export.AccessScope{})

		require.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, url)
	})
}

func newDownloadURLService(
	t *testing.T,
	getDownloadObject func(context.Context, int64, export.AccessScope) (export.StorageObject, error),
) *unload_excel.Service {
	t.Helper()

	repo := mocks.NewRepositoryMock(minimock.NewController(t))
	repo.GetDownloadObjectMock.Set(getDownloadObject)
	storage := mocks.NewS3Mock(minimock.NewController(t))
	storage.PresignFileDownloadMock.Set(func(_ context.Context, bucket, key string, expires time.Duration) (string, error) {
		assert.Equal(t, "bucket", bucket)
		assert.Equal(t, "file123.xlsx", key)
		assert.Positive(t, expires)
		assert.LessOrEqual(t, expires, time.Hour)
		return "https://s3.example.com/bucket/file123.xlsx", nil
	})
	storage.PresignFileDownloadMock.Optional()

	return newTestService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, storage, config.ObjectStorage{}, nil, "",
	)
}
