package admin_test

import (
	"context"
	"errors"
	"testing"

	adminrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestDeleteUnload_Success(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	var (
		deletedBucket string
		deletedKey    string
		deletedID     int64
	)

	repo := &MockRepository{
		getUnloadByID: func(_ context.Context, unloadID int64) (*adminrepo.Unload, error) {
			return &adminrepo.Unload{
				ID:  unloadID,
				URL: "https://storage.local/daca/reports/file.xlsx",
			}, nil
		},
		deleteUnloadByID: func(_ context.Context, unloadID int64) error {
			deletedID = unloadID
			return nil
		},
	}

	storage := &ReportStorageMock{
		bucket: "daca",
		deleteFile: func(_ context.Context, bucket, key string) error {
			deletedBucket = bucket
			deletedKey = key
			return nil
		},
	}

	svc := admin.NewService(repo, storage)

	err := svc.DeleteUnload(ctx, 15)
	require.NoError(t, err)
	assert.Equal(t, int64(15), deletedID)
	assert.Equal(t, "daca", deletedBucket)
	assert.Equal(t, "reports/file.xlsx", deletedKey)
}

func TestDeleteUnload_NotFound(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	repo := &MockRepository{
		getUnloadByID: func(_ context.Context, _ int64) (*adminrepo.Unload, error) {
			return nil, pgx.ErrNoRows
		},
	}

	svc := admin.NewService(repo, &ReportStorageMock{})
	err := svc.DeleteUnload(ctx, 1)
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
}

func TestClearAllExports_Success(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	deleted := map[string]bool{}
	truncated := false

	repo := &MockRepository{
		listUnloadURLs: func(_ context.Context) ([]string, error) {
			return []string{
				"https://storage.local/minio/daca/unloads/u1.xlsx",
			}, nil
		},
		listReportObjects: func(_ context.Context) ([]adminrepo.StorageObject, error) {
			return []adminrepo.StorageObject{{
				Bucket:    "daca",
				ObjectKey: "reports/r1.pdf",
			}}, nil
		},
		truncateExports: func(_ context.Context) error {
			truncated = true
			return nil
		},
	}

	storage := &ReportStorageMock{
		bucket: "daca",
		deleteFile: func(_ context.Context, bucket, key string) error {
			deleted[bucket+"/"+key] = true
			return nil
		},
	}

	svc := admin.NewService(repo, storage)
	count, err := svc.ClearAllExports(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
	assert.True(t, deleted["daca/unloads/u1.xlsx"])
	assert.True(t, deleted["daca/reports/r1.pdf"])
	assert.True(t, truncated)
}

func TestClearAllExports_DeleteError(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	repo := &MockRepository{
		listUnloadURLs: func(_ context.Context) ([]string, error) {
			return []string{"https://storage.local/daca/unloads/u1.xlsx"}, nil
		},
		listReportObjects: func(_ context.Context) ([]adminrepo.StorageObject, error) {
			return nil, nil
		},
		truncateExports: func(_ context.Context) error {
			return nil
		},
	}

	storage := &ReportStorageMock{
		bucket: "daca",
		deleteFile: func(_ context.Context, _, _ string) error {
			return errors.New("s3 unavailable")
		},
	}

	svc := admin.NewService(repo, storage)
	_, err := svc.ClearAllExports(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "delete unload file")
}
