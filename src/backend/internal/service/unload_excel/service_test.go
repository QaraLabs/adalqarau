package unloadexcel_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testWorkerID = "test-worker"

// MockRepository mocks the unload excel repository.
type MockRepository struct {
	createUnload                 func(ctx context.Context, unload export.Unload) (int64, error)
	getUnloadList                func(ctx context.Context) ([]export.Unload, error)
	getUnloadListByLogin         func(ctx context.Context, login string) ([]export.Unload, error)
	getDownloadURL               func(ctx context.Context, unloadID int64) (string, error)
	cancelUnload                 func(ctx context.Context, unloadID int64) error
	claimNextUnloadRequest       func(ctx context.Context, workerID string, leaseDuration time.Duration, maxAttempts, deadLetterBatchSize int, leaseExpiredDiagnostic string) (export.Unload, error)
	claimUnloadRequestByID       func(ctx context.Context, unloadID int64, workerID string, leaseDuration time.Duration, maxAttempts int, leaseExpiredDiagnostic string) (export.Unload, error)
	renewUnloadLease             func(ctx context.Context, unloadID int64, workerID, leaseToken string, leaseDuration time.Duration) (bool, error)
	claimCreationNotification    func(ctx context.Context, workerID string, leaseDuration time.Duration) (export.UnloadCreationNotification, error)
	completeCreationNotification func(ctx context.Context, unloadID int64, workerID, leaseToken string) (bool, error)
	failCreationNotification     func(ctx context.Context, unloadID int64, err error, workerID, leaseToken string, retryDelay time.Duration) (bool, error)
	failUnload                   func(ctx context.Context, unloadID int64, err error, workerID, leaseToken string, maxAttempts int, retryDelay time.Duration) (export.Status, bool, error)
	publishUnload                func(ctx context.Context, unloadID int64, url string, workerID, leaseToken string, leaseDuration time.Duration, publish func(context.Context) error) (bool, error)
}

func (m *MockRepository) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	if m.createUnload != nil {
		return m.createUnload(ctx, unload)
	}
	return 0, errors.New("not implemented")
}

func (m *MockRepository) GetUnloadList(ctx context.Context, _ export.AccessScope) ([]export.Unload, error) {
	if m.getUnloadList != nil {
		return m.getUnloadList(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetUnloadListByLogin(
	ctx context.Context,
	login string,
	_ export.AccessScope,
) ([]export.Unload, error) {
	if m.getUnloadListByLogin != nil {
		return m.getUnloadListByLogin(ctx, login)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetDownloadURL(ctx context.Context, unloadID int64, _ export.AccessScope) (string, error) {
	if m.getDownloadURL != nil {
		return m.getDownloadURL(ctx, unloadID)
	}
	return "", errors.New("not implemented")
}

func (m *MockRepository) CancelUnload(ctx context.Context, unloadID int64, _ export.AccessScope) error {
	if m.cancelUnload != nil {
		return m.cancelUnload(ctx, unloadID)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) ClaimNextUnloadRequest(
	ctx context.Context,
	workerID string,
	leaseDuration time.Duration,
	maxAttempts int,
	deadLetterBatchSize int,
	leaseExpiredDiagnostic string,
) (export.Unload, error) {
	if m.claimNextUnloadRequest != nil {
		return m.claimNextUnloadRequest(ctx, workerID, leaseDuration, maxAttempts, deadLetterBatchSize, leaseExpiredDiagnostic)
	}
	return export.Unload{}, errors.New("not implemented")
}

func (m *MockRepository) ClaimUnloadRequestByID(
	ctx context.Context,
	unloadID int64,
	workerID string,
	leaseDuration time.Duration,
	maxAttempts int,
	leaseExpiredDiagnostic string,
) (export.Unload, error) {
	if m.claimUnloadRequestByID != nil {
		return m.claimUnloadRequestByID(ctx, unloadID, workerID, leaseDuration, maxAttempts, leaseExpiredDiagnostic)
	}
	return export.Unload{}, errors.New("not implemented")
}

func (m *MockRepository) RenewUnloadLease(
	ctx context.Context,
	unloadID int64,
	workerID, leaseToken string,
	leaseDuration time.Duration,
) (bool, error) {
	if m.renewUnloadLease != nil {
		return m.renewUnloadLease(ctx, unloadID, workerID, leaseToken, leaseDuration)
	}
	return false, errors.New("not implemented")
}

func (m *MockRepository) ClaimNextUnloadCreationNotification(
	ctx context.Context,
	workerID string,
	leaseDuration time.Duration,
) (export.UnloadCreationNotification, error) {
	if m.claimCreationNotification != nil {
		return m.claimCreationNotification(ctx, workerID, leaseDuration)
	}
	return export.UnloadCreationNotification{}, errors.New("not implemented")
}

func (m *MockRepository) CompleteUnloadCreationNotification(
	ctx context.Context,
	unloadID int64,
	workerID, leaseToken string,
) (bool, error) {
	if m.completeCreationNotification != nil {
		return m.completeCreationNotification(ctx, unloadID, workerID, leaseToken)
	}
	return false, errors.New("not implemented")
}

func (m *MockRepository) FailUnloadCreationNotification(
	ctx context.Context,
	unloadID int64,
	err error,
	workerID, leaseToken string,
	retryDelay time.Duration,
) (bool, error) {
	if m.failCreationNotification != nil {
		return m.failCreationNotification(ctx, unloadID, err, workerID, leaseToken, retryDelay)
	}
	return false, errors.New("not implemented")
}

func (m *MockRepository) FailUnload(ctx context.Context, unloadID int64, err error, workerID, leaseToken string, maxAttempts int, retryDelay time.Duration) (export.Status, bool, error) {
	if m.failUnload != nil {
		return m.failUnload(ctx, unloadID, err, workerID, leaseToken, maxAttempts, retryDelay)
	}
	return export.UnloadStatusUnknown, false, errors.New("not implemented")
}

func (m *MockRepository) PublishUnload(
	ctx context.Context,
	unloadID int64,
	url, workerID, leaseToken string,
	leaseDuration time.Duration,
	publish func(context.Context) error,
) (bool, error) {
	if m.publishUnload != nil {
		return m.publishUnload(ctx, unloadID, url, workerID, leaseToken, leaseDuration, publish)
	}
	return false, errors.New("not implemented")
}

func (m *MockRepository) TrackE2EObject(context.Context, string, string, string) error {
	return nil
}

func (m *MockRepository) MarkE2EObjectUploaded(context.Context, string, string, string) error {
	return nil
}

func (m *MockRepository) RecordUnloadStagingObject(context.Context, int64, string, string, string, string) error {
	return nil
}
func (m *MockRepository) ClearUnloadStagingObject(context.Context, int64, string, string, string) error {
	return nil
}
func (m *MockRepository) ClaimNextUnloadStagingCleanup(context.Context, string, time.Duration, time.Duration) (export.UnloadStagingCleanup, error) {
	return export.UnloadStagingCleanup{}, pgx.ErrNoRows
}
func (m *MockRepository) CompleteUnloadStagingCleanup(context.Context, export.UnloadStagingCleanup, string) error {
	return nil
}
func (m *MockRepository) FailUnloadStagingCleanup(context.Context, export.UnloadStagingCleanup, string, error, time.Duration) error {
	return nil
}
func (m *MockRepository) RecordUnloadPublicationObject(context.Context, int64, string, string, string, string, string) error {
	return nil
}
func (m *MockRepository) ClearUnloadPublicationObject(context.Context, int64, string, string, string, string) error {
	return nil
}
func (m *MockRepository) ClaimNextUnloadPublicationCleanup(context.Context, string, time.Duration, time.Duration) (export.UnloadPublicationCleanup, error) {
	return export.UnloadPublicationCleanup{}, pgx.ErrNoRows
}
func (m *MockRepository) CompleteUnloadPublicationCleanup(context.Context, export.UnloadPublicationCleanup, string) error {
	return nil
}
func (m *MockRepository) FailUnloadPublicationCleanup(context.Context, export.UnloadPublicationCleanup, string, error, time.Duration) (export.UnloadPublicationFailure, error) {
	return export.UnloadPublicationFailure{}, nil
}

// MockS3 mocks the S3 interface.
type MockS3 struct {
	uploadObject        func(ctx context.Context, bucket, key string, body io.Reader, contentType string) (string, error)
	getFile             func(ctx context.Context, bucket, key string) ([]byte, error)
	getPermanentFileURL func(bucket, key string) (string, error)
}

func (m *MockS3) UploadObject(
	ctx context.Context,
	bucket, key string,
	body io.Reader,
	contentType string,
) (string, error) {
	if m.uploadObject != nil {
		return m.uploadObject(ctx, bucket, key, body, contentType)
	}
	return "", errors.New("not implemented")
}

func (m *MockS3) PublishObject(context.Context, string, string, string) error {
	return errors.New("not implemented")
}

func (m *MockS3) FileExists(context.Context, string, string) (bool, error) {
	return false, errors.New("not implemented")
}

func (m *MockS3) DeleteObject(context.Context, string, string) error {
	return errors.New("not implemented")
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

func (m *MockS3) GetBucket() string {
	return "test-bucket"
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

	_, err = repo.GetUnloadList(ctx, export.AccessScope{})
	require.Error(t, err)

	_, err = repo.GetUnloadListByLogin(ctx, "testuser", export.AccessScope{})
	require.Error(t, err)

	_, err = repo.GetDownloadURL(ctx, 1, export.AccessScope{})
	require.Error(t, err)

	err = repo.CancelUnload(ctx, 1, export.AccessScope{})
	require.Error(t, err)

	_, err = repo.ClaimNextUnloadRequest(
		ctx,
		testWorkerID,
		unload_excel.UnloadLeaseDuration,
		unload_excel.UnloadMaxAttempts,
		unload_excel.UnloadDeadLetterBatchSize,
		unload_excel.UnloadLeaseExpiredDiagnostic,
	)
	require.Error(t, err)

	_, err = repo.PublishUnload(ctx, 1, "http://example.com", testWorkerID, "lease-token", time.Minute, func(context.Context) error { return nil })
	require.Error(t, err)
}

func TestMockS3_Methods(t *testing.T) {
	t.Parallel()
	s3 := &MockS3{}
	ctx := t.Context()

	// Test that mock methods return errors when not implemented
	_, err := s3.UploadObject(ctx, "bucket", "key", io.Reader(nil), "text/plain")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not implemented")

	_, err = s3.GetFile(ctx, "bucket", "key")
	require.Error(t, err)

	_, err = s3.GetPermanentFileURL("bucket", "key")
	require.Error(t, err)
}

func TestNewUnloadExcelService(t *testing.T) {
	t.Parallel()

	repo := &MockRepository{}
	s3 := &MockS3{}
	minio := config.Minio{
		Endpoint: "localhost:9000",
		Bucket:   "test-bucket",
	}
	telegram := &MockTelegramService{}
	secretKey := "test-secret-key"

	service := unload_excel.NewUnloadExcelService(
		repo,
		nil, // contractDiff
		nil, // customerSupplierPair
		nil, // problematicContracts
		nil, // dumpingContracts
		nil, // minimalDumpingContracts
		nil, // frequentCobidders
		nil, // anomalousPrices
		nil, // contractFragmentation
		nil, // suspiciousContracts
		nil, // contract
		s3,
		minio,
		telegram,
		secretKey,
	)

	require.NotNil(t, service)
}

func TestNewUnloadExcelService_NilDependencies(t *testing.T) {
	t.Parallel()

	// Test that service can be created with nil dependencies
	// This is useful for tests that only need specific functionality
	service := unload_excel.NewUnloadExcelService(
		nil, // repo
		nil, // contractDiff
		nil, // customerSupplierPair
		nil, // problematicContracts
		nil, // dumpingContracts
		nil, // minimalDumpingContracts
		nil, // frequentCobidders
		nil, // anomalousPrices
		nil, // contractFragmentation
		nil, // suspiciousContracts
		nil, // contract
		nil, // s3
		config.Minio{},
		nil, // telegram
		"",  // secretKey
	)

	require.NotNil(t, service)
}

// MockTelegramService mocks the TelegramService interface.
type MockTelegramService struct {
	notifyUnloadCreated      func(ctx context.Context, unload export.Unload) error
	notifyUnloadCompleted    func(ctx context.Context, unload export.Unload) error
	notifyUserUnloadComplete func(ctx context.Context, unload export.Unload) error
}

func (m *MockTelegramService) NotifyUnloadCreated(ctx context.Context, unload export.Unload) error {
	if m.notifyUnloadCreated != nil {
		return m.notifyUnloadCreated(ctx, unload)
	}
	return errors.New("not implemented")
}

func (m *MockTelegramService) NotifyUnloadCompleted(
	ctx context.Context,
	unload export.Unload,
) error {
	if m.notifyUnloadCompleted != nil {
		return m.notifyUnloadCompleted(ctx, unload)
	}
	return errors.New("not implemented")
}

func (m *MockTelegramService) NotifyUserUnloadCompleted(
	ctx context.Context,
	unload export.Unload,
) error {
	if m.notifyUserUnloadComplete != nil {
		return m.notifyUserUnloadComplete(ctx, unload)
	}
	return errors.New("not implemented")
}

func TestMockTelegramService_Methods(t *testing.T) {
	t.Parallel()
	telegram := &MockTelegramService{}
	ctx := t.Context()
	unload := export.Unload{}

	// Test that mock methods return errors when not implemented
	err := telegram.NotifyUnloadCreated(ctx, unload)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not implemented")

	err = telegram.NotifyUnloadCompleted(ctx, unload)
	require.Error(t, err)

	err = telegram.NotifyUserUnloadCompleted(ctx, unload)
	require.Error(t, err)
}

func TestMockTelegramService_WithImplementation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	unload := export.Unload{ID: 1, Author: "testuser"}

	telegram := &MockTelegramService{
		notifyUnloadCreated: func(_ context.Context, u export.Unload) error {
			assert.Equal(t, int64(1), u.ID)
			return nil
		},
		notifyUnloadCompleted: func(_ context.Context, u export.Unload) error {
			assert.Equal(t, "testuser", u.Author)
			return nil
		},
		notifyUserUnloadComplete: func(_ context.Context, _ export.Unload) error {
			return nil
		},
	}

	err := telegram.NotifyUnloadCreated(ctx, unload)
	require.NoError(t, err)

	err = telegram.NotifyUnloadCompleted(ctx, unload)
	require.NoError(t, err)

	err = telegram.NotifyUserUnloadCompleted(ctx, unload)
	require.NoError(t, err)
}

func TestMockRepository_WithImplementation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	expectedUnloads := []export.Unload{
		{ID: 1, Author: "user1"},
		{ID: 2, Author: "user2"},
	}

	repo := &MockRepository{
		getUnloadList: func(_ context.Context) ([]export.Unload, error) {
			return expectedUnloads, nil
		},
		createUnload: func(_ context.Context, _ export.Unload) (int64, error) {
			return 100, nil
		},
		cancelUnload: func(_ context.Context, id int64) error {
			if id == 999 {
				return errors.New("not found")
			}
			return nil
		},
	}

	// Test GetUnloadList
	unloads, err := repo.GetUnloadList(ctx, export.AccessScope{})
	require.NoError(t, err)
	assert.Equal(t, expectedUnloads, unloads)

	// Test CreateUnload
	id, err := repo.CreateUnload(ctx, export.Unload{})
	require.NoError(t, err)
	assert.Equal(t, int64(100), id)

	// Test CancelUnload - success
	err = repo.CancelUnload(ctx, 1, export.AccessScope{})
	require.NoError(t, err)

	// Test CancelUnload - not found
	err = repo.CancelUnload(ctx, 999, export.AccessScope{})
	require.Error(t, err)
}

func TestMockS3_WithImplementation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	s3 := &MockS3{
		uploadObject: func(_ context.Context, bucket, key string, _ io.Reader, _ string) (string, error) {
			return bucket + "/" + key, nil
		},
		getFile: func(_ context.Context, bucket, key string) ([]byte, error) {
			return []byte("file content for " + bucket + "/" + key), nil
		},
		getPermanentFileURL: func(bucket, key string) (string, error) {
			return "https://s3.example.com/" + bucket + "/" + key, nil
		},
	}

	// Test UploadFile
	location, err := s3.UploadObject(ctx, "test-bucket", "test-key", io.Reader(nil), "text/plain")
	require.NoError(t, err)
	assert.Equal(t, "test-bucket/test-key", location)

	// Test GetFile
	data, err := s3.GetFile(ctx, "test-bucket", "test-key")
	require.NoError(t, err)
	assert.Equal(t, []byte("file content for test-bucket/test-key"), data)

	// Test GetPermanentFileURL
	url, err := s3.GetPermanentFileURL("test-bucket", "test-key")
	require.NoError(t, err)
	assert.Equal(t, "https://s3.example.com/test-bucket/test-key", url)
}
