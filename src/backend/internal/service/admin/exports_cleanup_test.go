package admin_test

import (
	"context"
	"errors"
	"testing"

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

	dbStub := &adminDBStub{
		unloadByID: []any{int64(15), "https://storage.local/daca/reports/file.xlsx"},
	}

	storage := &ReportStorageMock{
		bucket: "daca",
		deleteFile: func(_ context.Context, bucket, key string) error {
			deletedBucket = bucket
			deletedKey = key
			return nil
		},
	}

	svc := newAdminService(dbStub, storage)

	err := svc.DeleteUnload(ctx, 15)
	require.NoError(t, err)
	deletedID = dbStub.deletedUnloadID
	assert.Equal(t, int64(15), deletedID)
	assert.Equal(t, "daca", deletedBucket)
	assert.Equal(t, "reports/file.xlsx", deletedKey)
}

func TestDeleteUnload_NotFound(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	svc := newAdminService(&adminDBStub{unloadByIDErr: pgx.ErrNoRows}, &ReportStorageMock{})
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

	dbStub := &adminDBStub{
		unloadURLs: []string{
			"https://storage.local/minio/daca/unloads/u1.xlsx",
		},
		reportObjects: [][]any{{"daca", "reports/r1.pdf"}},
	}

	storage := &ReportStorageMock{
		bucket: "daca",
		deleteFile: func(_ context.Context, bucket, key string) error {
			deleted[bucket+"/"+key] = true
			return nil
		},
	}

	svc := newAdminService(dbStub, storage)
	count, err := svc.ClearAllExports(ctx)
	require.NoError(t, err)
	truncated = dbStub.truncated
	assert.Equal(t, int64(2), count)
	assert.True(t, deleted["daca/unloads/u1.xlsx"])
	assert.True(t, deleted["daca/reports/r1.pdf"])
	assert.True(t, truncated)
}

func TestClearAllExports_DeleteError(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	dbStub := &adminDBStub{
		unloadURLs: []string{"https://storage.local/daca/unloads/u1.xlsx"},
	}

	storage := &ReportStorageMock{
		bucket: "daca",
		deleteFile: func(_ context.Context, _, _ string) error {
			return errors.New("s3 unavailable")
		},
	}

	svc := newAdminService(dbStub, storage)
	_, err := svc.ClearAllExports(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "delete unload file")
}
