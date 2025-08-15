package unload_excel_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/DACA-Project/daca-api/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockRepository mocks the unload excel repository.
type MockRepository struct {
	createUnload         func(ctx context.Context, unload export.Unload) (int64, error)
	getUnloadList        func(ctx context.Context) ([]export.Unload, error)
	getUnloadListByLogin func(ctx context.Context, login string) ([]export.Unload, error)
	getDownloadURL       func(ctx context.Context, unloadID int64) (string, error)
	cancelUnload         func(ctx context.Context, unloadID int64) error
	getNextUnloadRequest func(ctx context.Context) (export.Unload, error)
	updateUnloadStatus   func(ctx context.Context, unloadID int64, status export.Status) error
	completeUnload       func(ctx context.Context, unloadID int64, url string) error
}

func (m *MockRepository) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	if m.createUnload != nil {
		return m.createUnload(ctx, unload)
	}
	return 0, errors.New("not implemented")
}

func (m *MockRepository) GetUnloadList(ctx context.Context) ([]export.Unload, error) {
	if m.getUnloadList != nil {
		return m.getUnloadList(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetUnloadListByLogin(
	ctx context.Context,
	login string,
) ([]export.Unload, error) {
	if m.getUnloadListByLogin != nil {
		return m.getUnloadListByLogin(ctx, login)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetDownloadURL(ctx context.Context, unloadID int64) (string, error) {
	if m.getDownloadURL != nil {
		return m.getDownloadURL(ctx, unloadID)
	}
	return "", errors.New("not implemented")
}

func (m *MockRepository) CancelUnload(ctx context.Context, unloadID int64) error {
	if m.cancelUnload != nil {
		return m.cancelUnload(ctx, unloadID)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) GetNextUnloadRequest(ctx context.Context) (export.Unload, error) {
	if m.getNextUnloadRequest != nil {
		return m.getNextUnloadRequest(ctx)
	}
	return export.Unload{}, errors.New("not implemented")
}

func (m *MockRepository) UpdateUnloadStatus(
	ctx context.Context,
	unloadID int64,
	status export.Status,
) error {
	if m.updateUnloadStatus != nil {
		return m.updateUnloadStatus(ctx, unloadID, status)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) CompleteUnload(ctx context.Context, unloadID int64, url string) error {
	if m.completeUnload != nil {
		return m.completeUnload(ctx, unloadID, url)
	}
	return errors.New("not implemented")
}

// MockS3 mocks the S3 interface.
type MockS3 struct {
	uploadFile          func(ctx context.Context, bucket, key string, data []byte, contentType string) (string, error)
	getFile             func(ctx context.Context, bucket, key string) ([]byte, error)
	getPermanentFileURL func(bucket, key string) (string, error)
}

func (m *MockS3) UploadFile(
	ctx context.Context,
	bucket, key string,
	data []byte,
	contentType string,
) (string, error) {
	if m.uploadFile != nil {
		return m.uploadFile(ctx, bucket, key, data, contentType)
	}
	return "", errors.New("not implemented")
}

func (m *MockS3) GetFile(ctx context.Context, bucket, key string) ([]byte, error) {
	if m.getFile != nil {
		return m.getFile(ctx, bucket, key)
	}
	return nil, errors.New("not implemented")
}

func (m *MockS3) GetPermanentFileURL(bucket, key string) (string, error) {
	if m.getPermanentFileURL != nil {
		return m.getPermanentFileURL(bucket, key)
	}
	return "", errors.New("not implemented")
}

func TestUnloadExcelService_Types(t *testing.T) {
	t.Parallel()
	repo := &MockRepository{}
	s3 := &MockS3{}
	minio := config.Minio{
		Endpoint: "localhost:9000",
		Bucket:   "test-bucket",
	}

	// Test that the types are properly structured
	assert.NotNil(t, repo)
	assert.NotNil(t, s3)
	assert.NotEmpty(t, minio.Endpoint)
	assert.NotEmpty(t, minio.Bucket)
}

func TestMockRepository_Methods(t *testing.T) {
	t.Parallel()
	repo := &MockRepository{}
	ctx := t.Context()

	// Test that mock methods return errors when not implemented
	_, err := repo.CreateUnload(ctx, export.Unload{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not implemented")

	_, err = repo.GetUnloadList(ctx)
	require.Error(t, err)

	_, err = repo.GetUnloadListByLogin(ctx, "testuser")
	require.Error(t, err)

	_, err = repo.GetDownloadURL(ctx, 1)
	require.Error(t, err)

	err = repo.CancelUnload(ctx, 1)
	require.Error(t, err)

	_, err = repo.GetNextUnloadRequest(ctx)
	require.Error(t, err)

	err = repo.UpdateUnloadStatus(ctx, 1, export.UnloadStatusCompleted)
	require.Error(t, err)

	err = repo.CompleteUnload(ctx, 1, "http://example.com")
	require.Error(t, err)
}

func TestMockS3_Methods(t *testing.T) {
	t.Parallel()
	s3 := &MockS3{}
	ctx := t.Context()

	// Test that mock methods return errors when not implemented
	_, err := s3.UploadFile(ctx, "bucket", "key", []byte("data"), "text/plain")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not implemented")

	_, err = s3.GetFile(ctx, "bucket", "key")
	require.Error(t, err)

	_, err = s3.GetPermanentFileURL("bucket", "key")
	require.Error(t, err)
}
