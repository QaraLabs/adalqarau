package exports

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newProcessService(repo Repository, storage S3, telegram TelegramService) *Service {
	return newTestService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil,
		storage,
		config.ObjectStorage{},
		telegram,
		"test-secret",
	)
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

// fakeSpool admits every export; begin, when set, decides how admission ends.
type fakeSpool struct {
	begin func(context.Context) error
}

func (s fakeSpool) Begin(ctx context.Context) (context.Context, func() error, error) {
	if s.begin != nil {
		if err := s.begin(ctx); err != nil {
			return nil, nil, err
		}
	}
	return ctx, func() error { return nil }, nil
}

// newAttemptService processes requests whose generation fails, because it has
// no workbook renderer: it exercises everything around an attempt.
func newAttemptService(repo Repository, storage S3, telegram TelegramService) *Service {
	service := newProcessService(repo, storage, telegram)
	service.allIndicatorsSpool = fakeSpool{}
	return service
}

func TestProcessUnloadPutsAFailedAttemptBackForRetry(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seed(export.Unload{ID: 42})
	telegram := &fakeTelegram{}
	service := newAttemptService(repo, newFakeObjectStore(), telegram)

	err := service.ProcessUnload(t.Context(), 42, false)

	require.ErrorContains(t, err, "workbook renderer is not configured", "River retries on the error")
	row := repo.row(42)
	assert.Equal(t, export.UnloadStatusCreated, row.unload.Status)
	assert.Contains(t, row.lastError, "workbook renderer is not configured")
	assert.Empty(t, row.unload.LeaseToken)
	assert.False(t, row.failureNoticeDue)
	_, notices := service.scheduled()
	assert.Empty(t, notices, "a retry is not a failure yet")
	_, _, personal := telegram.sent()
	assert.Empty(t, personal)
}

func TestProcessUnloadFailsTheFinalAttemptAndSchedulesItsNotice(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seed(export.Unload{ID: 42})
	service := newAttemptService(repo, newFakeObjectStore(), &fakeTelegram{})

	err := service.ProcessUnload(t.Context(), 42, true)

	require.ErrorContains(t, err, "workbook renderer is not configured")
	row := repo.row(42)
	assert.Equal(t, export.UnloadStatusFailed, row.unload.Status)
	assert.Contains(t, row.lastError, "workbook renderer is not configured")
	assert.True(t, row.failureNoticeDue)
	_, notices := service.scheduled()
	assert.Equal(t, []int64{42}, notices)
}

func TestProcessUnloadKeepsTheRequestWhenItsNoticeCannotBeScheduled(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seed(export.Unload{ID: 42})
	service := newAttemptService(repo, newFakeObjectStore(), &fakeTelegram{})
	service.fakeQueue().err = errors.New("queue is down")

	err := service.ProcessUnload(t.Context(), 42, true)

	require.ErrorContains(t, err, "queue is down")
	row := repo.row(42)
	assert.Equal(t, export.UnloadStatusInProgress, row.unload.Status,
		"failing without its notice would leave the author untold; reconciliation fails it later")
	assert.False(t, row.failureNoticeDue)
}

func TestProcessUnloadRecordsAFailureAfterItsContextEnds(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seed(export.Unload{ID: 42})
	service := newAttemptService(repo, newFakeObjectStore(), &fakeTelegram{})
	// River ends the attempt's context at its timeout.
	ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
	defer cancel()
	service.allIndicatorsSpool = fakeSpool{begin: func(context.Context) error {
		ctx, cancel = context.WithDeadline(ctx, time.Now())
		<-ctx.Done()
		return ctx.Err()
	}}

	err := service.ProcessUnload(ctx, 42, true)

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Equal(t, export.UnloadStatusFailed, repo.row(42).unload.Status)
	_, notices := service.scheduled()
	assert.Equal(t, []int64{42}, notices)
}

func TestProcessUnloadKeepsAFinalAttemptAShutdownInterrupts(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seed(export.Unload{ID: 42})
	service := newAttemptService(repo, newFakeObjectStore(), &fakeTelegram{})
	ctx, cancel := context.WithCancel(t.Context())
	// A shutdown cancels the attempt, and River runs it again uncounted.
	service.allIndicatorsSpool = fakeSpool{begin: func(context.Context) error {
		cancel()
		return context.Canceled
	}}

	err := service.ProcessUnload(ctx, 42, true)

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, export.UnloadStatusCreated, repo.row(42).unload.Status)
	_, notices := service.scheduled()
	assert.Empty(t, notices)
}

// After a deploy the published build can lack what an export reads until the
// next build is ready. The request waits for it even on its last attempt, but
// not forever.
func TestProcessUnloadWaitsForTheBuildOfItsRelease(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		age    time.Duration
		status export.Status
		waits  bool
	}{
		"while a build can still be running": {age: time.Hour, status: export.UnloadStatusCreated, waits: true},
		"after no build came":                {age: unloadBuildWait + time.Minute, status: export.UnloadStatusFailed},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository()
			repo.seed(export.Unload{ID: 42, CreatedAt: time.Now().Add(-test.age)})
			service := newAttemptService(repo, newFakeObjectStore(), &fakeTelegram{})
			service.allIndicatorsSpool = fakeSpool{begin: func(context.Context) error {
				return fmt.Errorf("read prices: %w", apperror.ErrAnalyticsOutdated)
			}}

			err := service.ProcessUnload(t.Context(), 42, true)

			require.ErrorIs(t, err, apperror.ErrAnalyticsOutdated)
			assert.Equal(t, test.waits, errors.Is(err, ErrUnloadWaitsForBuild))
			assert.Equal(t, test.status, repo.row(42).unload.Status)
			_, notices := service.scheduled()
			assert.Equal(t, test.waits, len(notices) == 0, "the author hears only of a failure")
		})
	}
}

func TestProcessUnloadStopsQuietlyWhenItsRequestIsTakenOver(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seed(export.Unload{ID: 42})
	storage := newFakeObjectStore()
	// The author cancels the request while its workbook is generated.
	service := newAttemptService(repo, storage, &fakeTelegram{})
	service.allIndicatorsSpool = fakeSpool{begin: func(context.Context) error {
		_, err := repo.ClaimUnload(context.Background(), 42)
		assert.NoError(t, err)
		return fmt.Errorf("stop: %w", errUnloadLeaseLost)
	}}

	require.NoError(t, service.ProcessUnload(t.Context(), 42, true))
	_, notices := service.scheduled()
	assert.Empty(t, notices)
}

func TestProcessUnloadIgnoresRequestsThatNeedNoWork(t *testing.T) {
	t.Parallel()

	for _, status := range []export.Status{
		export.UnloadStatusCompleted, export.UnloadStatusFailed, export.UnloadStatusCanceled,
	} {
		repo := newFakeRepository()
		repo.seed(export.Unload{ID: 42, Status: status})
		service := newAttemptService(repo, newFakeObjectStore(), &fakeTelegram{})

		require.NoError(t, service.ProcessUnload(t.Context(), 42, true), "status %d", status)
		assert.Equal(t, status, repo.row(42).unload.Status)
		require.NoError(t, service.ProcessUnload(t.Context(), 43, true), "a deleted request")
		_, notices := service.scheduled()
		assert.Empty(t, notices)
	}
}

func TestProcessUnloadFencesOutAnEarlierAttempt(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	stale := repo.seedClaimed(export.Unload{ID: 42})
	service := newAttemptService(repo, newFakeObjectStore(), &fakeTelegram{})

	require.Error(t, service.ProcessUnload(t.Context(), 42, false))

	published, err := repo.PublishUnload(t.Context(), 42, "bucket", "report.xlsx", stale.LeaseToken,
		func(context.Context) error {
			t.Error("a fenced attempt must not copy")
			return nil
		})
	require.NoError(t, err)
	assert.False(t, published)
	changed, err := repo.FailUnload(t.Context(), 42, stale.LeaseToken, errors.New("late"), true,
		service.queue.EnqueueFailureNotificationTx)
	require.NoError(t, err)
	assert.False(t, changed)
	assert.Equal(t, export.UnloadStatusCreated, repo.row(42).unload.Status)
}

func TestProcessUnloadSettlesAnEarlierAttemptsObjectsFirst(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	storage := newFakeObjectStore()
	earlier := repo.seedClaimed(export.Unload{ID: 42})
	require.NoError(t, repo.RecordUnloadStagingObject(t.Context(), 42, "bucket", ".staging/earlier", earlier.LeaseToken))
	require.NoError(t, repo.RecordUnloadPublicationObject(
		t.Context(), 42, "bucket", "unloads/earlier/report.xlsx", "earlier-token", earlier.LeaseToken,
	))
	storage.put("bucket", ".staging/earlier", "partial")
	storage.put("bucket", "unloads/earlier/report.xlsx", "uncommitted")
	service := newAttemptService(repo, storage, &fakeTelegram{})

	require.ErrorContains(t, service.ProcessUnload(t.Context(), 42, false), "workbook renderer is not configured")

	row := repo.row(42)
	assert.Nil(t, row.staging)
	assert.Nil(t, row.publication)
	assert.ElementsMatch(t, []string{".staging/earlier", "unloads/earlier/report.xlsx"}, storage.deletedKeys())
}

func TestProcessUnloadFailsWhileAnEarlierObjectCannotBeDeleted(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	storage := newFakeObjectStore()
	earlier := repo.seedClaimed(export.Unload{ID: 42})
	require.NoError(t, repo.RecordUnloadStagingObject(t.Context(), 42, "bucket", ".staging/earlier", earlier.LeaseToken))
	storage.failDelete = errors.New("storage is down")
	service := newAttemptService(repo, storage, &fakeTelegram{})

	err := service.ProcessUnload(t.Context(), 42, false)

	require.ErrorContains(t, err, "storage is down")
	row := repo.row(42)
	assert.Equal(t, export.UnloadStatusCreated, row.unload.Status)
	require.NotNil(t, row.staging, "the object stays recorded until it is gone")
	assert.Equal(t, "storage is down", row.staging.lastError)
}

func TestNotifyUnloadCreatedSendsOnce(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seedPendingNotification(export.Unload{ID: 42, Author: "owner"})
	sendErr := errors.New("telegram is down")
	telegram := &fakeTelegram{onCreated: func(context.Context) error { return sendErr }}
	service := newProcessService(repo, newFakeObjectStore(), telegram)

	require.ErrorIs(t, service.NotifyUnloadCreated(t.Context(), 42), sendErr, "River retries a failed send")
	assert.False(t, repo.row(42).createdNoticeSent)
	assert.Equal(t, export.UnloadStatusCreated, repo.row(42).unload.Status, "a notice never touches the export")

	telegram.onCreated = nil
	require.NoError(t, service.NotifyUnloadCreated(t.Context(), 42))
	require.NoError(t, service.NotifyUnloadCreated(t.Context(), 42), "a repeat finds nothing to send")
	require.NoError(t, service.NotifyUnloadCreated(t.Context(), 43), "a deleted request")

	assert.True(t, repo.row(42).createdNoticeSent)
	created, _, _ := telegram.sent()
	require.Len(t, created, 2)
	assert.Equal(t, "owner", created[1].Author)
}

func TestNotifyUnloadFailedTellsTheAuthorOnce(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seed(export.Unload{ID: 42, Author: "owner"})
	service := newAttemptService(repo, newFakeObjectStore(), &fakeTelegram{})
	require.Error(t, service.ProcessUnload(t.Context(), 42, true))
	telegram := &fakeTelegram{onUserCompleted: func() error { return errors.New("telegram is down") }}
	service.telegram = telegram

	require.ErrorContains(t, service.NotifyUnloadFailed(t.Context(), 42), "telegram is down")
	assert.True(t, repo.row(42).failureNoticeDue)

	telegram.onUserCompleted = nil
	require.NoError(t, service.NotifyUnloadFailed(t.Context(), 42))
	require.NoError(t, service.NotifyUnloadFailed(t.Context(), 42), "a repeat tells nobody again")

	_, _, told := telegram.sent()
	require.Len(t, told, 1)
	assert.Equal(t, export.UnloadStatusFailed, told[0].Status)
	assert.Equal(t, "owner", told[0].Author)
	assert.False(t, repo.row(42).failureNoticeDue)
}

func TestNotifyUnloadFailedOwesNothingWithoutAFinalFailure(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.seed(export.Unload{ID: 42})
	telegram := &fakeTelegram{}
	service := newAttemptService(repo, newFakeObjectStore(), telegram)
	require.Error(t, service.ProcessUnload(t.Context(), 42, false))

	require.NoError(t, service.NotifyUnloadFailed(t.Context(), 42))

	_, _, told := telegram.sent()
	assert.Empty(t, told)
}

func TestReconcileObjectsFailsRequestsAbandonedInProgress(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	abandoned := repo.seedClaimed(export.Unload{ID: 1})
	require.NoError(t, repo.RecordUnloadStagingObject(t.Context(), 1, "bucket", ".staging/abandoned", abandoned.LeaseToken))
	repo.advance(UnloadAbandonedAfter)
	repo.seedClaimed(export.Unload{ID: 2})
	storage := newFakeObjectStore()
	service := newCleanupService(repo, storage)

	require.NoError(t, service.ReconcileObjects(t.Context()))

	row := repo.row(1)
	assert.Equal(t, export.UnloadStatusFailed, row.unload.Status)
	assert.Equal(t, UnloadAbandonedDiagnostic, row.lastError)
	assert.True(t, row.failureNoticeDue)
	assert.Nil(t, row.staging, "its objects are settled in the same run")
	assert.Equal(t, []string{".staging/abandoned"}, storage.deletedKeys())
	assert.Equal(t, export.UnloadStatusInProgress, repo.row(2).unload.Status, "a recent attempt may still be running")
	_, notices := service.scheduled()
	assert.Equal(t, []int64{1}, notices)
}

func TestReconcileObjectsLeavesARunningAttemptsObjects(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	running := repo.seedClaimed(export.Unload{ID: 42})
	require.NoError(t, repo.RecordUnloadStagingObject(t.Context(), 42, "bucket", ".staging/running", running.LeaseToken))
	require.NoError(t, repo.RecordUnloadPublicationObject(
		t.Context(), 42, "bucket", "unloads/running/report.xlsx", "running-token", running.LeaseToken,
	))
	storage := newFakeObjectStore()

	require.NoError(t, newCleanupService(repo, storage).ReconcileObjects(t.Context()))

	assert.NotNil(t, repo.row(42).staging)
	assert.NotNil(t, repo.row(42).publication)
	assert.Empty(t, storage.deletedKeys())
}

func TestReconcileObjectsReturnsFailedBookkeeping(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	expected := errors.New("database is down")
	repo.failAll = expected

	require.ErrorIs(t, newCleanupService(repo, newFakeObjectStore()).ReconcileObjects(t.Context()), expected)
}

func TestUploadAndCompleteUnloadStreamsAndPropagatesReaderErrors(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repo := newFakeRepository()
	storage := newFakeObjectStore()
	telegram := &fakeTelegram{}
	service := newProcessService(repo, storage, telegram)

	unload := repo.seedClaimed(export.Unload{ID: 42})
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

	failedUnload := repo.seedClaimed(export.Unload{ID: 43})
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

func TestUploadAndCompleteUnloadFencedOutDeletesUniqueStagingWithoutPublishing(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	storage := newFakeObjectStore()
	telegram := &fakeTelegram{}
	unload := repo.seedClaimed(export.Unload{ID: 42})
	// A newer attempt claims the request during the upload, so this one is
	// fenced out by the time it publishes.
	storage.onUpload = func() {
		_, err := repo.ClaimUnload(context.Background(), 42)
		assert.NoError(t, err)
	}
	service := newProcessService(repo, storage, telegram)

	err := service.uploadAndCompleteUnload(t.Context(), unload, workbookStream("stale"), "report.xlsx")

	require.ErrorContains(t, err, "persist unload publication object", "a fenced attempt cannot record what it publishes")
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
	unload := repo.seedClaimed(export.Unload{ID: 42})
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
	unload := repo.seedClaimed(export.Unload{ID: 42})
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
	)

	assert.NotNil(t, service.repo)
	assert.NotNil(t, service.s3)
	assert.NotNil(t, service.telegram)
	assert.Equal(t, secretKey, service.secretKey)
}
