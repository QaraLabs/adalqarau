package unloadexcel

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/mocks"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testWorkerID = "test-worker"

func newProcessRepositoryMock(mc *minimock.Controller) *mocks.RepositoryMock {
	repo := mocks.NewRepositoryMock(mc)
	repo.RecordUnloadStagingObjectMock.Set(func(context.Context, int64, string, string, string, string) error { return nil })
	repo.RecordUnloadStagingObjectMock.Optional()
	repo.ClearUnloadStagingObjectMock.Set(func(context.Context, int64, string, string, string) error { return nil })
	repo.ClearUnloadStagingObjectMock.Optional()
	repo.ClaimNextUnloadStagingCleanupMock.Set(func(context.Context, string, time.Duration, time.Duration) (export.UnloadStagingCleanup, error) {
		return export.UnloadStagingCleanup{}, export.ErrNoPendingWork
	})
	repo.ClaimNextUnloadStagingCleanupMock.Optional()
	repo.RecordUnloadPublicationObjectMock.Set(func(context.Context, int64, string, string, string, string, string) error { return nil })
	repo.RecordUnloadPublicationObjectMock.Optional()
	repo.ClearUnloadPublicationObjectMock.Set(func(context.Context, int64, string, string, string, string) error { return nil })
	repo.ClearUnloadPublicationObjectMock.Optional()
	repo.ClaimNextUnloadPublicationCleanupMock.Set(func(context.Context, string, time.Duration, time.Duration) (export.UnloadPublicationCleanup, error) {
		return export.UnloadPublicationCleanup{}, export.ErrNoPendingWork
	})
	repo.ClaimNextUnloadPublicationCleanupMock.Optional()
	return repo
}

func TestMarkUnloadFailedNotifiesTerminalAttempt(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	repo.FailUnloadMock.Return(export.UnloadStatusFailed, true, nil)
	telegram.NotifyUserUnloadCompletedMock.Expect(minimock.AnyContext, export.Unload{ID: 42, Status: export.UnloadStatusFailed, LeaseToken: "lease-42"}).Return(nil)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	service.markUnloadFailed(t.Context(), export.Unload{ID: 42, LeaseToken: "lease-42"}, errors.New("terminal failure"))
}

func TestMarkUnloadFailedDoesNotNotifyBeforeDeadLetter(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	repo.FailUnloadMock.Return(export.UnloadStatusCreated, true, nil)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	service.markUnloadFailed(t.Context(), export.Unload{ID: 42}, errors.New("temporary failure"))
}

func TestProcessSingleUnloadRequestRequiresLeaseToken(t *testing.T) {
	t.Parallel()

	service := NewUnloadExcelService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, config.Minio{}, nil, "secret")
	err := service.ProcessSingleUnloadRequest(t.Context(), export.Unload{ID: 42})
	require.Error(t, err)
	require.Contains(t, err.Error(), "lease token is required")
}

func TestCreationNotificationFailureUsesIndependentRetryState(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	notificationErr := errors.New("temporary telegram failure")
	telegram.NotifyUnloadCreatedMock.Expect(
		minimock.AnyContext,
		export.Unload{ID: 42},
	).Return(notificationErr)
	repo.FailUnloadCreationNotificationMock.Expect(
		minimock.AnyContext,
		int64(42),
		notificationErr,
		testWorkerID,
		"notification-lease-42",
		UnloadCreationNotificationRetryDelay,
	).Return(true, nil)
	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)
	err := service.processUnloadCreationNotification(t.Context(), export.UnloadCreationNotification{
		Unload:     export.Unload{ID: 42},
		LeaseToken: "notification-lease-42",
	})
	require.ErrorContains(t, err, "temporary telegram failure")
}

func TestCreationNotificationSuccessCompletesItsOwnLease(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	unload := export.Unload{ID: 42}
	telegram.NotifyUnloadCreatedMock.Expect(minimock.AnyContext, unload).Return(nil)
	repo.CompleteUnloadCreationNotificationMock.Expect(
		minimock.AnyContext,
		int64(42),
		testWorkerID,
		"notification-lease-42",
	).Return(true, nil)
	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	require.NoError(t, service.processUnloadCreationNotification(t.Context(), export.UnloadCreationNotification{
		Unload:     unload,
		LeaseToken: "notification-lease-42",
	}))
}

func TestE2ECreationNotificationCompletesWithoutTelegramCall(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	repo.CompleteUnloadCreationNotificationMock.Expect(
		minimock.AnyContext,
		int64(42),
		testWorkerID,
		"notification-lease-42",
	).Return(true, nil)
	leaseReleased := false
	leaseManager := e2eNotificationLeaseManagerStub{
		acquire: func(ctx context.Context, actorID int32, runID, operationKind string) (func() error, error) {
			require.True(t, context_info.IsE2E(ctx))
			require.Equal(t, int32(7), actorID)
			require.Equal(t, "00000000-0000-4000-8000-000000000001", runID)
			require.Equal(t, "unload_creation_notification_worker", operationKind)
			return func() error {
				leaseReleased = true
				return nil
			}, nil
		},
	}
	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID).WithE2ERunLeaseManager(leaseManager)

	err := service.processUnloadCreationNotification(t.Context(), export.UnloadCreationNotification{
		Unload: export.Unload{
			ID:              42,
			CreatedByUserID: 7,
			E2ERunID:        "00000000-0000-4000-8000-000000000001",
		},
		LeaseToken: "notification-lease-42",
	})
	require.NoError(t, err)
	require.True(t, leaseReleased)
}

type e2eNotificationLeaseManagerStub struct {
	acquire func(context.Context, int32, string, string) (func() error, error)
}

func (stub e2eNotificationLeaseManagerStub) Acquire(
	ctx context.Context,
	actorID int32,
	runID string,
	operationKind string,
) (func() error, error) {
	return stub.acquire(ctx, actorID, runID, operationKind)
}

func TestProcessUnloadRequestsPrioritizesExportAndBoundsFailingNotificationBacklog(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	events := make([]string, 0, 2+UnloadCreationNotificationBatchSize)
	exportClaims := 0
	notificationClaims := 0
	repo.ClaimNextUnloadRequestMock.Set(func(
		context.Context,
		string,
		time.Duration,
		int,
		int,
		string,
	) (export.Unload, error) {
		events = append(events, "export-claim")
		exportClaims++
		if exportClaims == 1 {
			return export.Unload{
				ID:         42,
				Indicator:  export.IndicatorUnknown,
				LeaseToken: "export-lease-42",
			}, nil
		}
		return export.Unload{}, export.ErrNoPendingWork
	})
	repo.FailUnloadMock.Set(func(
		context.Context,
		int64,
		error,
		string,
		string,
		int,
		time.Duration,
	) (export.Status, bool, error) {
		events = append(events, "export-failed")
		return export.UnloadStatusCreated, true, nil
	})
	repo.ClaimNextUnloadCreationNotificationMock.Set(func(
		context.Context,
		string,
		time.Duration,
	) (export.UnloadCreationNotification, error) {
		events = append(events, "notification-claim")
		notificationClaims++
		return export.UnloadCreationNotification{
			Unload:     export.Unload{ID: int64(100 + notificationClaims)},
			LeaseToken: "notification-lease",
		}, nil
	})
	notificationErr := errors.New("telegram unavailable")
	telegram.NotifyUnloadCreatedMock.Set(func(context.Context, export.Unload) error {
		return notificationErr
	})
	repo.FailUnloadCreationNotificationMock.Set(func(
		context.Context,
		int64,
		error,
		string,
		string,
		time.Duration,
	) (bool, error) {
		return true, nil
	})
	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	processed, err := service.ProcessUnloadRequestsOnce(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1+UnloadCreationNotificationBatchSize, processed)
	require.Equal(t, UnloadCreationNotificationBatchSize, notificationClaims)
	require.GreaterOrEqual(t, len(events), 3)
	assert.Equal(t, []string{"export-claim", "export-failed", "export-claim"}, events[:3])
}

func TestCreationNotificationBatchStopsAtDeadline(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	repo.ClaimNextUnloadCreationNotificationMock.Set(func(
		context.Context,
		string,
		time.Duration,
	) (export.UnloadCreationNotification, error) {
		return export.UnloadCreationNotification{
			Unload:     export.Unload{ID: 42},
			LeaseToken: "notification-lease-42",
		}, nil
	})
	telegram.NotifyUnloadCreatedMock.Set(func(ctx context.Context, _ export.Unload) error {
		<-ctx.Done()
		return ctx.Err()
	})
	repo.FailUnloadCreationNotificationMock.Set(func(
		ctx context.Context,
		_ int64,
		_ error,
		_ string,
		_ string,
		_ time.Duration,
	) (bool, error) {
		return false, ctx.Err()
	})
	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	startedAt := time.Now()
	processed, err := service.processUnloadCreationNotifications(
		t.Context(),
		UnloadCreationNotificationBatchSize,
		20*time.Millisecond,
	)
	require.NoError(t, err)
	assert.Equal(t, 1, processed)
	assert.Less(t, time.Since(startedAt), time.Second)
}

func TestProcessWithLeaseReturnsRenewalLoss(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	repo.RenewUnloadLeaseMock.Set(func(context.Context, int64, string, string, time.Duration) (bool, error) {
		return false, nil
	})
	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, config.Minio{}, nil, "secret").WithWorkerID(testWorkerID)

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

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	renewalStarted := make(chan struct{})
	renewalCanceled := make(chan struct{})
	repo.RenewUnloadLeaseMock.Set(func(ctx context.Context, _ int64, _ string, _ string, _ time.Duration) (bool, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("renewal context must have a deadline")
		}
		close(renewalStarted)
		<-ctx.Done()
		close(renewalCanceled)
		return false, ctx.Err()
	})
	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, config.Minio{}, nil, "secret").WithWorkerID(testWorkerID)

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

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	renewed := make(chan struct{})
	repo.RenewUnloadLeaseMock.Set(func(context.Context, int64, string, string, time.Duration) (bool, error) {
		close(renewed)
		return false, nil
	})
	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, config.Minio{}, nil, "secret").WithWorkerID(testWorkerID)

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

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	renewed := make(chan struct{})
	repo.RenewUnloadLeaseMock.Set(func(context.Context, int64, string, string, time.Duration) (bool, error) {
		close(renewed)
		return false, nil
	})
	service := NewUnloadExcelService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, config.Minio{}, nil, "secret").WithWorkerID(testWorkerID)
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
	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)

	s3Mock.GetBucketMock.Return("bucket")
	s3Mock.UploadObjectMock.Set(func(_ context.Context, _ string, _ string, body io.Reader, _ string) (string, error) {
		data, err := io.ReadAll(body)
		if err != nil {
			return "", err
		}
		assert.Equal(t, []byte("xlsx"), data)
		return "object-key", nil
	})
	s3Mock.GetPermanentFileURLMock.Expect("bucket", "report.xlsx").Return("https://files/report.xlsx", nil)
	s3Mock.PublishObjectMock.Return(nil)
	s3Mock.DeleteObjectMock.Return(nil)
	repo.PublishUnloadMock.Set(func(
		publishCtx context.Context,
		id int64,
		url, workerID, leaseToken string,
		leaseDuration time.Duration,
		publish func(context.Context) error,
	) (bool, error) {
		require.Equal(t, int64(42), id)
		require.Equal(t, "https://files/report.xlsx", url)
		require.Equal(t, testWorkerID, workerID)
		require.Equal(t, "lease-42", leaseToken)
		require.Equal(t, UnloadLeaseDuration, leaseDuration)
		require.NoError(t, publish(publishCtx))
		return true, nil
	})
	telegram.NotifyUnloadCompletedMock.Return(nil)
	telegram.NotifyUserUnloadCompletedMock.Return(nil)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	reader, writer := io.Pipe()
	go func() {
		_, _ = writer.Write([]byte("xlsx"))
		_ = writer.Close()
	}()
	err := service.uploadAndCompleteUnload(ctx, export.Unload{ID: 42, LeaseToken: "lease-42"}, reader, "report.xlsx")
	require.NoError(t, err)

	failedReader, failedWriter := io.Pipe()
	expectedErr := errors.New("generator failed")
	_ = failedWriter.CloseWithError(expectedErr)
	err = service.uploadAndCompleteUnload(ctx, export.Unload{ID: 43}, failedReader, "failed.xlsx")
	require.ErrorIs(t, err, expectedErr)
}

func TestUploadAndCompleteUnloadLeaseLossDeletesUniqueStagingWithoutPublishing(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	s3Mock.GetBucketMock.Return("bucket")
	var uploadedKey, deletedKey string
	s3Mock.UploadObjectMock.Set(func(_ context.Context, _ string, key string, body io.Reader, _ string) (string, error) {
		uploadedKey = key
		_, err := io.ReadAll(body)
		return key, err
	})
	s3Mock.GetPermanentFileURLMock.Return("https://files/report.xlsx", nil)
	s3Mock.DeleteObjectMock.Set(func(_ context.Context, _ string, key string) error {
		deletedKey = key
		return nil
	})
	repo.PublishUnloadMock.Set(func(
		context.Context,
		int64,
		string,
		string,
		string,
		time.Duration,
		func(context.Context) error,
	) (bool, error) {
		return false, nil
	})
	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		nil,
		"test-secret",
	).WithWorkerID(testWorkerID)

	reader, writer := io.Pipe()
	go func() {
		_, _ = writer.Write([]byte("stale"))
		_ = writer.Close()
	}()
	err := service.uploadAndCompleteUnload(
		t.Context(),
		export.Unload{ID: 42, LeaseToken: "stale-lease"},
		reader,
		"report.xlsx",
	)
	require.ErrorContains(t, err, "lease was lost")
	require.Contains(t, uploadedKey, ".staging/")
	require.Equal(t, uploadedKey, deletedKey)
}

func TestUploadAndCompleteUnloadPublicationFailureCleansStaging(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	s3Mock.GetBucketMock.Return("bucket")
	var stagingKey string
	s3Mock.UploadObjectMock.Set(func(_ context.Context, _ string, key string, body io.Reader, _ string) (string, error) {
		stagingKey = key
		_, err := io.ReadAll(body)
		return key, err
	})
	s3Mock.GetPermanentFileURLMock.Return("https://files/report.xlsx", nil)
	s3Mock.PublishObjectMock.Return(errors.New("copy failed"))
	s3Mock.DeleteObjectMock.Set(func(_ context.Context, _ string, key string) error {
		require.Equal(t, stagingKey, key)
		return nil
	})
	repo.PublishUnloadMock.Set(func(
		ctx context.Context,
		_ int64,
		_, _, _ string,
		_ time.Duration,
		publish func(context.Context) error,
	) (bool, error) {
		return false, publish(ctx)
	})
	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		nil,
		"test-secret",
	).WithWorkerID(testWorkerID)

	reader, writer := io.Pipe()
	go func() {
		_, _ = writer.Write([]byte("xlsx"))
		_ = writer.Close()
	}()
	err := service.uploadAndCompleteUnload(
		t.Context(),
		export.Unload{ID: 42, LeaseToken: "lease-42"},
		reader,
		"report.xlsx",
	)
	require.ErrorContains(t, err, "copy failed")
}

func TestUploadAndCompleteUnloadCancellationClosesReader(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	uploadStarted := make(chan struct{})
	uploadFinished := make(chan error, 1)
	s3Mock.GetBucketMock.Return("bucket")
	s3Mock.DeleteObjectMock.Return(nil)
	s3Mock.UploadObjectMock.Set(func(_ context.Context, _ string, _ string, body io.Reader, _ string) (string, error) {
		close(uploadStarted)
		_, err := io.ReadAll(body)
		uploadFinished <- err
		return "", err
	})

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		nil,
		"test-secret",
	).WithWorkerID(testWorkerID)

	reader, writer := io.Pipe()
	result := make(chan error, 1)
	go func() {
		result <- service.uploadAndCompleteUnload(
			ctx,
			export.Unload{ID: 42, LeaseToken: "lease-42"},
			reader,
			"report.xlsx",
		)
	}()

	<-uploadStarted
	cancel()
	require.Error(t, <-uploadFinished)
	require.Error(t, <-result)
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

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	repo.ClaimNextUnloadCreationNotificationMock.Return(export.UnloadCreationNotification{}, export.ErrNoPendingWork)

	// Return export.ErrNoPendingWork to indicate no pending requests
	repo.ClaimNextUnloadRequestMock.Expect(
		minimock.AnyContext,
		testWorkerID,
		UnloadLeaseDuration,
		UnloadMaxAttempts,
		UnloadDeadLetterBatchSize,
		UnloadLeaseExpiredDiagnostic,
	).Return(export.Unload{}, export.ErrNoPendingWork)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	err := service.ProcessUnloadRequests(t.Context())

	require.NoError(t, err)
}

func TestProcessUnloadRequests_RepositoryError(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	expectedErr := errors.New("database connection failed")
	repo.ClaimNextUnloadRequestMock.Expect(
		minimock.AnyContext,
		testWorkerID,
		UnloadLeaseDuration,
		UnloadMaxAttempts,
		UnloadDeadLetterBatchSize,
		UnloadLeaseExpiredDiagnostic,
	).Return(export.Unload{}, expectedErr)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	err := service.ProcessUnloadRequests(t.Context())

	require.Error(t, err)
	assert.ErrorIs(t, err, expectedErr)
}

func TestProcessUnloadRequests_UnknownIndicator(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	repo.ClaimNextUnloadCreationNotificationMock.Return(export.UnloadCreationNotification{}, export.ErrNoPendingWork)

	callCount := 0
	repo.ClaimNextUnloadRequestMock.Set(func(_ context.Context, _ string, _ time.Duration, _ int, _ int, _ string) (export.Unload, error) {
		callCount++
		if callCount == 1 {
			return export.Unload{
				ID:         1,
				Indicator:  export.IndicatorUnknown,
				LeaseToken: "lease-1",
			}, nil
		}
		return export.Unload{}, export.ErrNoPendingWork
	})

	repo.FailUnloadMock.Return(export.UnloadStatusFailed, true, nil)
	telegram.NotifyUserUnloadCompletedMock.Return(nil)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	count, err := service.ProcessUnloadRequestsOnce(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestProcessUnloadRequests_CountFromErrors(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	repo.ClaimNextUnloadCreationNotificationMock.Return(export.UnloadCreationNotification{}, export.ErrNoPendingWork)

	callCount := 0
	repo.ClaimNextUnloadRequestMock.Set(func(_ context.Context, _ string, _ time.Duration, _ int, _ int, _ string) (export.Unload, error) {
		callCount++
		if callCount == 1 {
			return export.Unload{
				ID:         1,
				Indicator:  export.IndicatorUnknown,
				LeaseToken: "lease-1",
			}, nil
		}
		return export.Unload{}, export.ErrNoPendingWork
	})
	repo.FailUnloadMock.Return(export.UnloadStatusFailed, true, nil)
	telegram.NotifyUserUnloadCompletedMock.Return(nil)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	count, err := service.ProcessUnloadRequestsOnce(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestProcessUnloadRequests_NoRowsAfterClaim(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	repo.ClaimNextUnloadCreationNotificationMock.Return(export.UnloadCreationNotification{}, export.ErrNoPendingWork)

	repo.ClaimNextUnloadRequestMock.Expect(
		minimock.AnyContext,
		testWorkerID,
		UnloadLeaseDuration,
		UnloadMaxAttempts,
		UnloadDeadLetterBatchSize,
		UnloadLeaseExpiredDiagnostic,
	).Return(export.Unload{}, export.ErrNoPendingWork)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	).WithWorkerID(testWorkerID)

	err := service.ProcessUnloadRequests(t.Context())

	require.NoError(t, err)
}

func TestService_Fields(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := newProcessRepositoryMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	minio := config.Minio{
		Endpoint:  "localhost:9000",
		Bucket:    "test-bucket",
		AccessKey: "access",
		SecretKey: "secret",
	}
	secretKey := "file-secret"

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		minio,
		telegram,
		secretKey,
	).WithWorkerID(testWorkerID)

	assert.NotNil(t, service.repo)
	assert.NotNil(t, service.s3)
	assert.NotNil(t, service.telegram)
	assert.Equal(t, minio, service.minio)
	assert.Equal(t, secretKey, service.secretKey)
}
