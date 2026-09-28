package admin_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		unloadByID:    []any{int64(15), "", new("daca"), new("reports/file.xlsx")},
		queueOnDelete: [][]any{{int64(1), "daca", "reports/file.xlsx"}},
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
	assertApplicationError(t, err, apperror.CategoryNotFound, apperror.ReasonUnloadNotFound)
}

func TestClearAllExports_Success(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	deleted := map[string]bool{}
	truncated := false

	dbStub := &adminDBStub{
		queueOnDelete: [][]any{{int64(1), "daca", "unloads/u1.xlsx"}, {int64(2), "daca", "reports/r1.pdf"}},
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

func TestClearAllExports_StorageFailureLeavesDurableQueue(t *testing.T) {
	t.Parallel()

	ctx := adminContext(t.Context())

	dbStub := &adminDBStub{
		queueOnDelete: [][]any{{int64(1), "daca", "unloads/u1.xlsx"}},
	}

	storage := &ReportStorageMock{
		bucket: "daca",
		deleteFile: func(_ context.Context, _, _ string) error {
			return errors.New("s3 unavailable")
		},
	}

	svc := newAdminService(dbStub, storage)
	count, err := svc.ClearAllExports(ctx)
	require.NoError(t, err)
	assert.Zero(t, count)
	assert.True(t, dbStub.truncated)
	assert.Len(t, dbStub.queuedObjects, 1)
}

func TestClearAllExports_DatabaseErrorDoesNotDeleteObjects(t *testing.T) {
	t.Parallel()
	dbStub := &adminDBStub{deleteAllErr: errors.New("database unavailable")}
	storageCalled := false
	storage := &ReportStorageMock{deleteFile: func(context.Context, string, string) error {
		storageCalled = true
		return nil
	}}

	_, err := newAdminService(dbStub, storage).ClearAllExports(adminContext(t.Context()))
	require.Error(t, err)
	assert.False(t, storageCalled)
	assert.False(t, dbStub.truncated)
}
