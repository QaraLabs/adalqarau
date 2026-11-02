package exports

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_GetDownloadURL(t *testing.T) {
	t.Parallel()

	owner := export.AccessScope{UserID: 7, Login: "owner"}
	completed := func(id int64, key string, expiresIn time.Duration) export.Unload {
		expiresAt := time.Now().Add(expiresIn)
		return export.Unload{
			ID: id, OwnerUserID: 7, Status: export.UnloadStatusCompleted,
			OutputBucket: "bucket", OutputKey: key, OutputExpiresAt: &expiresAt,
		}
	}

	t.Run("presigns the requested object for its remaining lifetime", func(t *testing.T) {
		t.Parallel()

		const expectedURL = "https://s3.example.com/bucket/file123.xlsx"
		repo := newFakeRepository()
		repo.seed(completed(123, "file123.xlsx", time.Hour), completed(124, "other.xlsx", time.Hour))
		storage := newFakeObjectStore()
		service := newUseCaseService(repo, storage, nil)

		url, err := service.GetDownloadURL(t.Context(), 123, owner)

		require.NoError(t, err)
		assert.Equal(t, expectedURL, url)
		require.Len(t, storage.presigned, 1)
		assert.Equal(t, "bucket", storage.presigned[0].bucket)
		assert.Equal(t, "file123.xlsx", storage.presigned[0].key)
		assert.Positive(t, storage.presigned[0].expires)
		assert.LessOrEqual(t, storage.presigned[0].expires, time.Hour)
	})

	t.Run("caps the URL lifetime", func(t *testing.T) {
		t.Parallel()

		repo := newFakeRepository()
		repo.seed(completed(123, "file123.xlsx", 2*DownloadURLTTL))
		storage := newFakeObjectStore()
		service := newUseCaseService(repo, storage, nil)

		_, err := service.GetDownloadURL(t.Context(), 123, owner)

		require.NoError(t, err)
		require.Len(t, storage.presigned, 1)
		assert.Equal(t, DownloadURLTTL, storage.presigned[0].expires)
	})

	t.Run("returns repository errors and an empty URL", func(t *testing.T) {
		t.Parallel()

		repositoryErr := errors.New("repository unavailable")
		repo := newFakeRepository()
		repo.failAll = repositoryErr
		service := newUseCaseService(repo, newFakeObjectStore(), nil)

		url, err := service.GetDownloadURL(t.Context(), 456, owner)

		require.Error(t, err)
		assert.ErrorIs(t, err, repositoryErr)
		assert.Empty(t, url)
	})

	t.Run("returns presign errors and an empty URL", func(t *testing.T) {
		t.Parallel()

		repo := newFakeRepository()
		repo.seed(completed(123, "file123.xlsx", time.Hour))
		storage := newFakeObjectStore()
		storage.failPresign = errors.New("presign failed")
		service := newUseCaseService(repo, storage, nil)

		url, err := service.GetDownloadURL(t.Context(), 123, owner)

		require.ErrorIs(t, err, storage.failPresign)
		assert.Empty(t, url)
	})

	t.Run("hides unloads outside the caller's scope", func(t *testing.T) {
		t.Parallel()

		repo := newFakeRepository()
		repo.seed(completed(123, "file123.xlsx", time.Hour))
		service := newUseCaseService(repo, newFakeObjectStore(), nil)

		url, err := service.GetDownloadURL(t.Context(), 123, export.AccessScope{UserID: 8, Login: "stranger"})

		require.ErrorIs(t, err, export.ErrUnloadNotFound)
		assert.Empty(t, url)
	})

	t.Run("forwards a cancelled context", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		repo := newFakeRepository()
		repo.seed(completed(789, "file789.xlsx", time.Hour))
		service := newUseCaseService(repo, newFakeObjectStore(), nil)

		url, err := service.GetDownloadURL(ctx, 789, owner)

		require.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, url)
	})
}
