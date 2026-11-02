package exports

import (
	"context"
	"errors"
	"io"
	"path"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testWorkerID = "test-worker"

func newProcessService(repo Repository, storage S3, telegram TelegramService) *Service {
	return newTestService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil,
		storage,
		config.ObjectStorage{},
		telegram,
		"test-secret",
	).withWorkerID(testWorkerID)
}

// workbookStream is the reader side of a finished workbook render.
func workbookStream(content string) *io.PipeReader {
	reader, writer := io.Pipe()
	go func() {
		_, _ = writer.Write([]byte(content))
		_ = writer.Close()
	}()
	return reader
}

func TestMarkUnloadFailedNotifiesTerminalAttempt(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	telegram := &fakeTelegram{}
	unload := repo.seedClaimed(export.Unload{ID: 42}, testWorkerID, UnloadMaxAttempts)
	service := newProcessService(repo, newFakeObjectStore(), telegram)

	service.markUnloadFailed(t.Context(), unload, errors.New("terminal failure"))

	row := repo.row(42)
	assert.Equal(t, export.UnloadStatusFailed, row.unload.Status)
	assert.Equal(t, "terminal failure", row.lastError)
	assert.True(t, row.retryAt.IsZero())
	_, _, personal := telegram.sent()
	require.Len(t, personal, 1)
	assert.Equal(t, int64(42), personal[0].ID)
	assert.Equal(t, export.UnloadStatusFailed, personal[0].Status)
	assert.Equal(t, unload.LeaseToken, personal[0].LeaseToken)
}

func TestMarkUnloadFailedDoesNotNotifyBeforeDeadLetter(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	telegram := &fakeTelegram{}
	unload := repo.seedClaimed(export.Unload{ID: 42}, testWorkerID, 1)
	service := newProcessService(repo, newFakeObjectStore(), telegram)

	service.markUnloadFailed(t.Context(), unload, errors.New("temporary failure"))

	row := repo.row(42)
	assert.Equal(t, export.UnloadStatusCreated, row.unload.Status)
	assert.Equal(t, UnloadRetryDelay, repo.retryDelay(row.retryAt))
	_, _, personal := telegram.sent()
	assert.Empty(t, personal)
}

func TestProcessSingleUnloadRequestRequiresLeaseToken(t *testing.T) {
	t.Parallel()

	service := newTestService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, config.ObjectStorage{}, nil, "secret")
	err := service.ProcessSingleUnloadRequest(t.Context(), export.Unload{ID: 42})
	require.Error(t, err)
	require.Contains(t, err.Error(), "lease token is required")
}

func TestCreationNotificationFailureUsesIndependentRetryState(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seedPendingNotification(export.Unload{ID: 42})
	telegram := &fakeTelegram{onCreated: func(context.Context) error {
		return errors.New("temporary telegram failure")
	}}
	service := newProcessService(repo, newFakeObjectStore(), telegram)
	notification, err := repo.ClaimNextUnloadCreationNotification(t.Context(), testWorkerID, UnloadCreationNotificationLeaseDuration)
	require.NoError(t, err)

	err = service.processUnloadCreationNotification(t.Context(), notification)

	require.ErrorContains(t, err, "temporary telegram failure")
	row := repo.row(42)
	assert.False(t, row.notification.sent)
	assert.Equal(t, "temporary telegram failure", row.notification.lastError)
	assert.Equal(t, UnloadCreationNotificationRetryDelay, repo.retryDelay(row.notification.retryAt))
	assert.Empty(t, row.notification.leaseToken)
	// The export itself keeps its own state and attempts.
	assert.Equal(t, export.UnloadStatusCreated, row.unload.Status)
	assert.Zero(t, row.attempts)
	created, _, _ := telegram.sent()
	require.Len(t, created, 1)
	assert.Equal(t, int64(42), created[0].ID)
}

func TestCreationNotificationSuccessCompletesItsOwnLease(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seedPendingNotification(export.Unload{ID: 42})
	telegram := &fakeTelegram{}
	service := newProcessService(repo, newFakeObjectStore(), telegram)
	notification, err := repo.ClaimNextUnloadCreationNotification(t.Context(), testWorkerID, UnloadCreationNotificationLeaseDuration)
	require.NoError(t, err)

	require.NoError(t, service.processUnloadCreationNotification(t.Context(), notification))

	assert.True(t, repo.row(42).notification.sent)
	created, _, _ := telegram.sent()
	require.Len(t, created, 1)
	assert.Equal(t, int64(42), created[0].ID)
}

func TestProcessUnloadRequestsPrioritizesExportAndBoundsFailingNotificationBacklog(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seed(export.Unload{ID: 42, Indicator: export.IndicatorUnknown})
	backlog := 2 * UnloadCreationNotificationBatchSize
	for id := range backlog {
		repo.seedPendingNotification(export.Unload{ID: int64(100 + id), Status: export.UnloadStatusCompleted})
	}
	telegram := &fakeTelegram{onCreated: func(context.Context) error {
		return errors.New("telegram unavailable")
	}}
	service := newProcessService(repo, newFakeObjectStore(), telegram)

	processed, err := service.ProcessUnloadRequestsOnce(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1+UnloadCreationNotificationBatchSize, processed)
	created, _, _ := telegram.sent()
	assert.Len(t, created, UnloadCreationNotificationBatchSize)
	events := repo.events()
	require.GreaterOrEqual(t, len(events), 3)
	assert.Equal(t, []string{"export-claim", "export-failed", "export-claim"}, events[:3])
	claims := 0
	for _, event := range events {
		if event == "notification-claim" {
			claims++
		}
	}
	assert.Equal(t, UnloadCreationNotificationBatchSize, claims)
	assert.Zero(t, repo.row(int64(100+backlog-1)).notification.attempts, "the batch must leave the rest of the backlog alone")
}

func TestDeadLetteredRowTellsItsOwnerOnce(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seedAbandoned(export.Unload{ID: 42, Author: "owner"}, UnloadMaxAttempts)
	repo.advance(UnloadLeaseDuration + time.Second)
	telegram := &fakeTelegram{}
	service := newProcessService(repo, newFakeObjectStore(), telegram)

	_, err := service.ProcessUnloadRequestsOnce(t.Context())
	require.NoError(t, err)
	_, _, told := telegram.sent()
	require.Len(t, told, 1)
	assert.Equal(t, export.UnloadStatusFailed, told[0].Status)
	assert.Equal(t, "owner", told[0].Author)

	repo.advance(24 * time.Hour)
	_, err = service.ProcessUnloadRequestsOnce(t.Context())
	require.NoError(t, err)
	_, _, told = telegram.sent()
	assert.Len(t, told, 1, "another sweep tells nobody again")
}

func TestDeadLetterNoticeSurvivesAFailedSend(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seedAbandoned(export.Unload{ID: 42, Author: "owner"}, UnloadMaxAttempts)
	repo.advance(UnloadLeaseDuration + time.Second)
	sendErr := errors.New("telegram is down")
	telegram := &fakeTelegram{onUserCompleted: func() error { return sendErr }}
	service := newProcessService(repo, newFakeObjectStore(), telegram)

	_, err := service.ProcessUnloadRequestsOnce(t.Context())
	require.NoError(t, err)
	assert.Equal(t, sendErr.Error(), repo.row(42).failureNotice.lastError)

	telegram.onUserCompleted = nil
	repo.advance(UnloadFailureNotificationRetryDelay)
	_, err = service.ProcessUnloadRequestsOnce(t.Context())
	require.NoError(t, err)
	_, _, told := telegram.sent()
	assert.Len(t, told, 1)
}

func TestCreationNotificationBatchStopsAtDeadline(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seedPendingNotification(
		export.Unload{ID: 42, Status: export.UnloadStatusCompleted},
		export.Unload{ID: 43, Status: export.UnloadStatusCompleted},
	)
	telegram := &fakeTelegram{onCreated: func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}}
	service := newProcessService(repo, newFakeObjectStore(), telegram)

	startedAt := time.Now()
	processed, err := service.processUnloadCreationNotifications(
		t.Context(),
		UnloadCreationNotificationBatchSize,
		20*time.Millisecond,
	)
	require.NoError(t, err)
	assert.Equal(t, 1, processed)
	assert.Less(t, time.Since(startedAt), time.Second)
	assert.Zero(t, repo.row(43).notification.attempts, "work after the deadline must stay queued")
}

func TestProcessWithLeaseReturnsRenewalLoss(t *testing.T) {
	t.Parallel()

	repo := renewalStub{renew: func(context.Context) (bool, error) { return false, nil }}
	service := newProcessService(repo, nil, nil)

	err := service.processWithLeaseInterval(
		t.Context(),
		export.Unload{ID: 42, LeaseToken: "lease-42"},
		time.Millisecond,
		func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		},
	)
	require.ErrorIs(t, err, errUnloadLeaseLost)
}

func TestProcessWithLeaseCancelsInFlightRenewalAfterWork(t *testing.T) {
	t.Parallel()

	renewalStarted := make(chan struct{})
	renewalCanceled := make(chan struct{})
	repo := renewalStub{renew: func(ctx context.Context) (bool, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("renewal context must have a deadline")
		}
		close(renewalStarted)
		<-ctx.Done()
		close(renewalCanceled)
		return false, ctx.Err()
	}}
	service := newProcessService(repo, nil, nil)

	err := service.processWithLeaseInterval(
		t.Context(),
		export.Unload{ID: 42, LeaseToken: "lease-42"},
		time.Millisecond,
		func(context.Context) error {
			<-renewalStarted
			return nil
		},
	)
	require.NoError(t, err)
	select {
	case <-renewalCanceled:
	default:
		t.Fatal("renewal was not canceled when work finished")
	}
}

func TestProcessWithLeaseSuccessfulWorkWinsLateRenewalLoss(t *testing.T) {
	t.Parallel()

	renewed := make(chan struct{})
	repo := renewalStub{renew: func(context.Context) (bool, error) {
		close(renewed)
		return false, nil
	}}
	service := newProcessService(repo, nil, nil)

	err := service.processWithLeaseInterval(
		t.Context(),
		export.Unload{ID: 42, LeaseToken: "lease-42"},
		time.Millisecond,
		func(context.Context) error {
			<-renewed
			return nil
		},
	)
	require.NoError(t, err)
}

func TestProcessWithLeasePreservesWorkErrorAfterRenewalLoss(t *testing.T) {
	t.Parallel()

	renewed := make(chan struct{})
	repo := renewalStub{renew: func(context.Context) (bool, error) {
		close(renewed)
		return false, nil
	}}
	service := newProcessService(repo, nil, nil)
	expectedErr := errors.New("work failed")

	err := service.processWithLeaseInterval(
		t.Context(),
		export.Unload{ID: 42, LeaseToken: "lease-42"},
		time.Millisecond,
		func(context.Context) error {
			<-renewed
			return expectedErr
		},
	)
	require.ErrorIs(t, err, expectedErr)
}

func TestUploadAndCompleteUnloadStreamsAndPropagatesReaderErrors(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repo := newFakeRepository()
	storage := newFakeObjectStore()
	telegram := &fakeTelegram{}
	service := newProcessService(repo, storage, telegram)

	unload := repo.seedClaimed(export.Unload{ID: 42}, testWorkerID, 1)
	require.NoError(t, service.uploadAndCompleteUnload(ctx, unload, workbookStream("xlsx"), "report.xlsx"))

	row := repo.row(42)
	assert.Equal(t, export.UnloadStatusCompleted, row.unload.Status)
	assert.Equal(t, "bucket", row.unload.OutputBucket)
	finalKey := unloadAttemptKey(unload.LeaseToken, "report.xlsx")
	assert.Equal(t, finalKey, row.unload.OutputKey)
	assert.Equal(t, "report.xlsx", path.Base(finalKey), "a download keeps its name")
	assert.NotContains(t, finalKey, unload.LeaseToken)
	assert.NotEqual(t, finalKey, unloadAttemptKey("another-attempt", "report.xlsx"))
	assert.Nil(t, row.staging, "a finished unload keeps no staging record")
	assert.Nil(t, row.publication, "a finished unload keeps no publication record")
	content, published := storage.object("bucket", finalKey)
	require.True(t, published)
	assert.Equal(t, "xlsx", content)
	uploaded := storage.uploadedKeys()
	require.Len(t, uploaded, 1)
	assert.Equal(t, uploaded, storage.deletedKeys(), "the staging object must be deleted")
	_, stagingRemains := storage.object("bucket", uploaded[0])
	assert.False(t, stagingRemains)
	_, general, personal := telegram.sent()
	for _, notified := range [][]export.Unload{general, personal} {
		require.Len(t, notified, 1)
		assert.Equal(t, export.UnloadStatusCompleted, notified[0].Status)
		assert.Equal(t, finalKey, notified[0].OutputKey)
	}

	failedUnload := repo.seedClaimed(export.Unload{ID: 43}, testWorkerID, 1)
	failedReader, failedWriter := io.Pipe()
	expectedErr := errors.New("generator failed")
	_ = failedWriter.CloseWithError(expectedErr)
	err := service.uploadAndCompleteUnload(ctx, failedUnload, failedReader, "failed.xlsx")
	require.ErrorIs(t, err, expectedErr)
	_, published = storage.object("bucket", "failed.xlsx")
	assert.False(t, published)
	assert.Equal(t, export.UnloadStatusInProgress, repo.row(43).unload.Status)
	assert.Nil(t, repo.row(43).staging)
}

func TestUploadAndCompleteUnloadLeaseLossDeletesUniqueStagingWithoutPublishing(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	storage := newFakeObjectStore()
	telegram := &fakeTelegram{}
	// The upload outlives the lease, so the worker is stale by the time it publishes.
	storage.onUpload = func() { repo.advance(UnloadLeaseDuration) }
	unload := repo.seedClaimed(export.Unload{ID: 42}, testWorkerID, 1)
	service := newProcessService(repo, storage, telegram)

	err := service.uploadAndCompleteUnload(t.Context(), unload, workbookStream("stale"), "report.xlsx")

	require.ErrorContains(t, err, "lease was lost")
	uploaded := storage.uploadedKeys()
	require.Len(t, uploaded, 1)
	require.Contains(t, uploaded[0], ".staging/")
	require.Equal(t, uploaded, storage.deletedKeys())
	_, published := storage.object("bucket", unloadAttemptKey(unload.LeaseToken, "report.xlsx"))
	assert.False(t, published)
	assert.Equal(t, export.UnloadStatusInProgress, repo.row(42).unload.Status)
	_, general, personal := telegram.sent()
	assert.Empty(t, general)
	assert.Empty(t, personal)
}

func TestUploadAndCompleteUnloadPublicationFailureCleansStaging(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	storage := newFakeObjectStore()
	storage.failPublish = errors.New("copy failed")
	unload := repo.seedClaimed(export.Unload{ID: 42}, testWorkerID, 1)
	service := newProcessService(repo, storage, &fakeTelegram{})

	err := service.uploadAndCompleteUnload(t.Context(), unload, workbookStream("xlsx"), "report.xlsx")

	require.ErrorContains(t, err, "copy failed")
	require.Equal(t, storage.uploadedKeys(), storage.deletedKeys())
	_, published := storage.object("bucket", unloadAttemptKey(unload.LeaseToken, "report.xlsx"))
	assert.False(t, published)
}

func TestUploadAndCompleteUnloadCancellationClosesReader(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	repo := newFakeRepository()
	storage := newFakeObjectStore()
	uploadStarted := make(chan struct{})
	storage.onUpload = func() { close(uploadStarted) }
	unload := repo.seedClaimed(export.Unload{ID: 42}, testWorkerID, 1)
	service := newProcessService(repo, storage, &fakeTelegram{})

	// The writer never finishes, so only closing the reader can end the upload.
	reader, writer := io.Pipe()
	result := make(chan error, 1)
	go func() {
		result <- service.uploadAndCompleteUnload(ctx, unload, reader, "report.xlsx")
	}()

	<-uploadStarted
	cancel()
	require.ErrorIs(t, <-result, io.ErrClosedPipe)
	assert.Len(t, storage.deletedKeys(), 1, "the staging key must be cleaned up after cancellation")
	assert.Nil(t, repo.row(42).staging)
	_ = writer.Close()
}

func TestGenerateFileName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		indicatorName string
		id            int64
		secretKey     string
		wantPrefix    string
		wantErr       bool
	}{
		{
			name:          "contract diff indicator",
			indicatorName: "contract_diff",
			id:            123,
			secretKey:     "test-secret",
			wantPrefix:    "contract_diff_123_",
			wantErr:       false,
		},
		{
			name:          "dumping contracts indicator",
			indicatorName: "dumping_contracts",
			id:            456,
			secretKey:     "another-secret",
			wantPrefix:    "dumping_contracts_456_",
			wantErr:       false,
		},
		{
			name:          "large ID",
			indicatorName: "pairs",
			id:            9999999999,
			secretKey:     "secret",
			wantPrefix:    "pairs_9999999999_",
			wantErr:       false,
		},
		{
			name:          "zero ID",
			indicatorName: "test",
			id:            0,
			secretKey:     "secret",
			wantPrefix:    "test_0_",
			wantErr:       false,
		},
		{
			name:          "empty secret key returns error",
			indicatorName: "test",
			id:            1,
			secretKey:     "",
			wantPrefix:    "",
			wantErr:       true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fileName, err := generateFileName(tc.indicatorName, tc.id, tc.secretKey)

			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, fileName, "filename should not be empty")
			assert.Contains(t, fileName, tc.wantPrefix)
			assert.Contains(t, fileName, ".xlsx")
		})
	}
}

func TestGenerateFileName_ConsistentOutput(t *testing.T) {
	t.Parallel()

	// Same inputs should produce same outputs
	fileName1, err1 := generateFileName("test", 123, "secret")
	require.NoError(t, err1)

	fileName2, err2 := generateFileName("test", 123, "secret")
	require.NoError(t, err2)

	assert.Equal(t, fileName1, fileName2)
}

func TestGenerateFileName_DifferentSecrets(t *testing.T) {
	t.Parallel()

	// Different secrets should produce different file names
	fileName1, err1 := generateFileName("test", 123, "secret1")
	require.NoError(t, err1)

	fileName2, err2 := generateFileName("test", 123, "secret2")
	require.NoError(t, err2)

	assert.NotEqual(t, fileName1, fileName2)
}

func TestProcessUnloadRequests_NoRowsError(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	service := newProcessService(repo, newFakeObjectStore(), &fakeTelegram{})

	err := service.ProcessUnloadRequests(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{"export-claim", "notification-claim"}, repo.events())
}

func TestProcessUnloadRequests_RepositoryError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("database connection failed")
	repo := newFakeRepository()
	repo.failAll = expectedErr
	service := newProcessService(repo, newFakeObjectStore(), &fakeTelegram{})

	err := service.ProcessUnloadRequests(t.Context())

	require.Error(t, err)
	assert.ErrorIs(t, err, expectedErr)
}

func TestProcessUnloadRequests_UnknownIndicator(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	telegram := &fakeTelegram{}
	repo.seedAbandoned(export.Unload{ID: 1, Indicator: export.IndicatorUnknown}, UnloadMaxAttempts-1)
	service := newProcessService(repo, newFakeObjectStore(), telegram)

	count, err := service.ProcessUnloadRequestsOnce(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, count)
	assert.Equal(t, export.UnloadStatusFailed, repo.row(1).unload.Status)
	_, _, personal := telegram.sent()
	require.Len(t, personal, 1)
	assert.Equal(t, int64(1), personal[0].ID)
}

func TestProcessUnloadRequests_ClaimPolicy(t *testing.T) {
	t.Parallel()

	t.Run("reclaims an expired lease and dead-letters an exhausted one", func(t *testing.T) {
		t.Parallel()

		repo := newFakeRepository()
		repo.seedAbandoned(export.Unload{ID: 1}, UnloadMaxAttempts)
		repo.seedAbandoned(export.Unload{ID: 2}, 1)
		repo.seedClaimed(export.Unload{ID: 3}, "live-worker", 1)
		service := newProcessService(repo, newFakeObjectStore(), &fakeTelegram{})

		count, err := service.ProcessUnloadRequestsOnce(t.Context())

		require.NoError(t, err)
		assert.Equal(t, 2, count, "the retried export and the notice of the dead letter")
		exhausted := repo.row(1)
		assert.Equal(t, export.UnloadStatusFailed, exhausted.unload.Status)
		assert.Equal(t, UnloadLeaseExpiredDiagnostic, exhausted.lastError)
		retried := repo.row(2)
		assert.Equal(t, 2, retried.attempts)
		assert.Equal(t, export.UnloadStatusCreated, retried.unload.Status)
		live := repo.row(3)
		assert.Equal(t, export.UnloadStatusInProgress, live.unload.Status)
		assert.Equal(t, "live-worker", live.workerID)
	})

	t.Run("bounds dead letters per claim", func(t *testing.T) {
		t.Parallel()

		repo := newFakeRepository()
		for id := range UnloadDeadLetterBatchSize + 1 {
			repo.seedAbandoned(export.Unload{ID: int64(id + 1)}, UnloadMaxAttempts)
		}
		service := newProcessService(repo, newFakeObjectStore(), &fakeTelegram{})

		_, err := service.ProcessUnloadRequestsOnce(t.Context())

		require.NoError(t, err)
		assert.Equal(t, export.UnloadStatusFailed, repo.row(UnloadDeadLetterBatchSize).unload.Status)
		assert.Equal(t, export.UnloadStatusInProgress, repo.row(UnloadDeadLetterBatchSize+1).unload.Status)
	})
}

func TestProcessUnloadRequests_CountFromErrors(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seedAbandoned(export.Unload{ID: 1, Indicator: export.IndicatorUnknown}, UnloadMaxAttempts-1)
	service := newProcessService(repo, newFakeObjectStore(), &fakeTelegram{})

	count, err := service.ProcessUnloadRequestsOnce(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestService_Fields(t *testing.T) {
	t.Parallel()

	objectStorage := config.ObjectStorage{
		Endpoint:  "localhost:9000",
		Bucket:    "test-bucket",
		AccessKey: "access",
		SecretKey: "secret",
	}
	secretKey := "file-secret"

	service := newTestService(
		newFakeRepository(),
		nil, nil, nil, nil, nil, nil, nil, nil, nil,
		newFakeObjectStore(),
		objectStorage,
		&fakeTelegram{},
		secretKey,
	).withWorkerID(testWorkerID)

	assert.NotNil(t, service.repo)
	assert.NotNil(t, service.s3)
	assert.NotNil(t, service.telegram)
	assert.Equal(t, secretKey, service.secretKey)
}
