package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

type reliabilityQueriesStub struct {
	claimParams                db.ClaimNextUnloadRequestParams
	notificationClaimParams    db.ClaimNextUnloadCreationNotificationParams
	notificationCompleteParams db.CompleteUnloadCreationNotificationParams
	notificationFailParams     db.FailUnloadCreationNotificationParams
	failParams                 db.FailUnloadParams
	completeParams             db.CompleteUnloadParams
	completeErr                error
	renewErr                   error
	renewParams                db.RenewUnloadLeaseParams
	publicationLockParams      db.LockUnloadForPublicationParams
	publicationLockErr         error
	events                     *[]string
}

func (q *reliabilityQueriesStub) ClaimNextUnloadCreationNotification(
	_ context.Context,
	arg db.ClaimNextUnloadCreationNotificationParams,
) (db.ClaimNextUnloadCreationNotificationRow, error) {
	q.notificationClaimParams = arg
	leaseToken := arg.LeaseToken
	return db.ClaimNextUnloadCreationNotificationRow{
		ID:                            42,
		Request:                       []byte(`{}`),
		CreatedNotificationLeaseToken: &leaseToken,
	}, nil
}

func (q *reliabilityQueriesStub) ClaimNextUnloadRequest(_ context.Context, arg db.ClaimNextUnloadRequestParams) (db.ClaimNextUnloadRequestRow, error) {
	q.claimParams = arg
	leaseToken := arg.LeaseToken
	return db.ClaimNextUnloadRequestRow{Request: []byte(`{}`), LeaseToken: &leaseToken}, nil
}

func (q *reliabilityQueriesStub) ClaimUnloadRequestByID(context.Context, db.ClaimUnloadRequestByIDParams) (db.ClaimUnloadRequestByIDRow, error) {
	return db.ClaimUnloadRequestByIDRow{}, errors.New("unexpected claim by id")
}
func (q *reliabilityQueriesStub) RenewUnloadLease(_ context.Context, arg db.RenewUnloadLeaseParams) (int32, error) {
	q.renewParams = arg
	if q.renewErr != nil {
		return 0, q.renewErr
	}
	return int32(export.UnloadStatusInProgress), nil
}

func (q *reliabilityQueriesStub) FailUnload(_ context.Context, arg db.FailUnloadParams) (int32, error) {
	q.failParams = arg
	return int32(export.UnloadStatusCreated), nil
}

func (q *reliabilityQueriesStub) LockUnloadForPublication(_ context.Context, arg db.LockUnloadForPublicationParams) (int64, error) {
	q.publicationLockParams = arg
	if q.events != nil {
		*q.events = append(*q.events, "lock")
	}
	if q.publicationLockErr != nil {
		return 0, q.publicationLockErr
	}
	return int64(arg.ID), nil
}

func (q *reliabilityQueriesStub) CompleteUnload(_ context.Context, arg db.CompleteUnloadParams) (int32, error) {
	q.completeParams = arg
	if q.events != nil {
		*q.events = append(*q.events, "complete")
	}
	if q.completeErr != nil {
		return 0, q.completeErr
	}
	return int32(export.UnloadStatusCompleted), nil
}
func (q *reliabilityQueriesStub) CreateUnloadRequest(context.Context, db.CreateUnloadRequestParams) (int64, error) {
	return 0, errors.New("unexpected create")
}
func (q *reliabilityQueriesStub) GetUnloadDownloadURL(context.Context, db.GetUnloadDownloadURLParams) (string, error) {
	return "", errors.New("unexpected url")
}
func (q *reliabilityQueriesStub) ListUnloadRequests(context.Context, db.ListUnloadRequestsParams) ([]db.ListUnloadRequestsRow, error) {
	return nil, errors.New("unexpected list")
}
func (q *reliabilityQueriesStub) ListUnloadRequestsByAuthor(context.Context, db.ListUnloadRequestsByAuthorParams) ([]db.ListUnloadRequestsByAuthorRow, error) {
	return nil, errors.New("unexpected author list")
}
func (q *reliabilityQueriesStub) CompleteUnloadCreationNotification(
	_ context.Context,
	arg db.CompleteUnloadCreationNotificationParams,
) (pgtype.Timestamptz, error) {
	q.notificationCompleteParams = arg
	return pgtype.Timestamptz{Time: time.Now(), Valid: true}, nil
}
func (q *reliabilityQueriesStub) FailUnloadCreationNotification(
	_ context.Context,
	arg db.FailUnloadCreationNotificationParams,
) (int32, error) {
	q.notificationFailParams = arg
	return 1, nil
}
func (q *reliabilityQueriesStub) NotifyUnloadCreated(context.Context, db.NotifyUnloadCreatedParams) error {
	return errors.New("unexpected notify")
}
func (q *reliabilityQueriesStub) UpdateUnloadStatus(context.Context, db.UpdateUnloadStatusParams) (int64, error) {
	return 0, errors.New("unexpected status")
}
func (q *reliabilityQueriesStub) TrackE2ETestObject(
	context.Context,
	db.TrackE2ETestObjectParams,
) (int64, error) {
	return 0, errors.New("unexpected e2e object tracking")
}
func (q *reliabilityQueriesStub) MarkE2ETestObjectUploaded(
	context.Context,
	db.MarkE2ETestObjectUploadedParams,
) (int64, error) {
	return 0, errors.New("unexpected e2e object upload marking")
}
func (q *reliabilityQueriesStub) RecordUnloadStagingObject(context.Context, db.RecordUnloadStagingObjectParams) (int64, error) {
	return 0, errors.New("unexpected staging record")
}
func (q *reliabilityQueriesStub) ClearUnloadStagingObject(context.Context, db.ClearUnloadStagingObjectParams) (int64, error) {
	return 0, errors.New("unexpected staging clear")
}
func (q *reliabilityQueriesStub) ClaimNextUnloadStagingCleanup(context.Context, db.ClaimNextUnloadStagingCleanupParams) (db.ClaimNextUnloadStagingCleanupRow, error) {
	return db.ClaimNextUnloadStagingCleanupRow{}, errors.New("unexpected staging cleanup claim")
}
func (q *reliabilityQueriesStub) CompleteUnloadStagingCleanup(context.Context, db.CompleteUnloadStagingCleanupParams) (int64, error) {
	return 0, errors.New("unexpected staging cleanup completion")
}
func (q *reliabilityQueriesStub) FailUnloadStagingCleanup(context.Context, db.FailUnloadStagingCleanupParams) (int32, error) {
	return 0, errors.New("unexpected staging cleanup failure")
}
func (q *reliabilityQueriesStub) RecordUnloadPublicationObject(context.Context, db.RecordUnloadPublicationObjectParams) (int64, error) {
	return 0, errors.New("unexpected publication record")
}
func (q *reliabilityQueriesStub) ClearUnloadPublicationObject(context.Context, db.ClearUnloadPublicationObjectParams) (int64, error) {
	return 0, errors.New("unexpected publication clear")
}
func (q *reliabilityQueriesStub) ClaimNextUnloadPublicationCleanup(context.Context, db.ClaimNextUnloadPublicationCleanupParams) (db.ClaimNextUnloadPublicationCleanupRow, error) {
	return db.ClaimNextUnloadPublicationCleanupRow{}, errors.New("unexpected publication cleanup claim")
}
func (q *reliabilityQueriesStub) CompleteUnloadPublicationCleanup(context.Context, db.CompleteUnloadPublicationCleanupParams) (int64, error) {
	return 0, errors.New("unexpected publication cleanup completion")
}
func (q *reliabilityQueriesStub) FailUnloadPublicationCleanup(context.Context, db.FailUnloadPublicationCleanupParams) (db.FailUnloadPublicationCleanupRow, error) {
	return db.FailUnloadPublicationCleanupRow{}, errors.New("unexpected publication cleanup failure")
}

type publicationTxStub struct {
	pgx.Tx
	events    *[]string
	commitErr error
}

func (tx *publicationTxStub) Commit(context.Context) error {
	*tx.events = append(*tx.events, "commit")
	return tx.commitErr
}

func (tx *publicationTxStub) Rollback(context.Context) error {
	return nil
}

type publicationTxSourceStub struct {
	tx pgx.Tx
}

func (source publicationTxSourceStub) Begin(context.Context) (pgx.Tx, error) {
	return source.tx, nil
}

func TestPublishUnloadFencesCopyAndCompletionInOneTransaction(t *testing.T) {
	events := []string{}
	queries := &reliabilityQueriesStub{events: &events}
	tx := &publicationTxStub{events: &events}
	repo := NewUnloadExcelRepository(
		publicationTxSourceStub{tx: tx},
		queries,
		func(pgx.Tx) Queries { return queries },
	)

	changed, err := repo.PublishUnload(
		t.Context(),
		42,
		"https://files/report.xlsx",
		"worker",
		"lease",
		30*time.Minute,
		func(context.Context) error {
			events = append(events, "copy")
			return nil
		},
	)
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, []string{"lock", "copy", "complete", "commit"}, events)
	require.Equal(t, int32(42), queries.publicationLockParams.ID)
	require.Equal(t, "lease", queries.publicationLockParams.LeaseToken)
	require.Equal(t, int32(1800), queries.publicationLockParams.LeaseDurationSeconds)
}

func TestPublishUnloadDoesNotCopyAfterLeaseLoss(t *testing.T) {
	events := []string{}
	queries := &reliabilityQueriesStub{events: &events, publicationLockErr: pgx.ErrNoRows}
	tx := &publicationTxStub{events: &events}
	repo := NewUnloadExcelRepository(
		publicationTxSourceStub{tx: tx},
		queries,
		func(pgx.Tx) Queries { return queries },
	)

	changed, err := repo.PublishUnload(
		t.Context(),
		42,
		"https://files/report.xlsx",
		"worker",
		"stale-lease",
		30*time.Minute,
		func(context.Context) error {
			t.Fatal("stale lease published object")
			return nil
		},
	)
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, []string{"lock"}, events)
}

func TestPublishUnloadLeavesCopiedObjectForReconciliationWhenCompleteFails(t *testing.T) {
	events := []string{}
	queries := &reliabilityQueriesStub{events: &events, completeErr: errors.New("injected complete failure")}
	tx := &publicationTxStub{events: &events}
	repo := NewUnloadExcelRepository(
		publicationTxSourceStub{tx: tx},
		queries,
		func(pgx.Tx) Queries { return queries },
	)

	changed, err := repo.PublishUnload(
		t.Context(), 42, "https://files/report.xlsx", "worker", "lease", 30*time.Minute,
		func(context.Context) error {
			events = append(events, "copy")
			return nil
		},
	)
	require.ErrorContains(t, err, "injected complete failure")
	require.False(t, changed)
	require.Equal(t, []string{"lock", "copy", "complete"}, events)
}

func TestPublishUnloadLeavesUncertainCopiedObjectForReconciliationWhenCommitFails(t *testing.T) {
	events := []string{}
	queries := &reliabilityQueriesStub{events: &events}
	tx := &publicationTxStub{events: &events, commitErr: errors.New("injected uncertain commit failure")}
	repo := NewUnloadExcelRepository(
		publicationTxSourceStub{tx: tx},
		queries,
		func(pgx.Tx) Queries { return queries },
	)

	changed, err := repo.PublishUnload(
		t.Context(), 42, "https://files/report.xlsx", "worker", "lease", 30*time.Minute,
		func(context.Context) error {
			events = append(events, "copy")
			return nil
		},
	)
	require.ErrorContains(t, err, "injected uncertain commit failure")
	require.False(t, changed)
	require.Equal(t, []string{"lock", "copy", "complete", "commit"}, events)
}

func TestRepositoryClaimPassesLeasePolicy(t *testing.T) {
	queries := &reliabilityQueriesStub{}
	repo := NewUnloadExcelRepository(nil, queries, nil)

	unload, err := repo.ClaimNextUnloadRequest(t.Context(), "worker-1", 17*time.Minute, 4, 100, "lease expired")

	require.NoError(t, err)
	require.Equal(t, int32(export.UnloadStatusCreated), queries.claimParams.StatusCreated)
	require.Equal(t, int32(export.UnloadStatusInProgress), queries.claimParams.StatusInProgress)
	require.Equal(t, int32(export.UnloadStatusFailed), queries.claimParams.StatusFailed)
	require.Equal(t, "worker-1", queries.claimParams.WorkerID)
	require.Equal(t, int32((17*time.Minute)/time.Second), queries.claimParams.LeaseDurationSeconds)
	require.Equal(t, int32(4), queries.claimParams.MaxAttempts)
	require.Equal(t, int32(100), queries.claimParams.DeadLetterBatchSize)
	require.NotEmpty(t, unload.LeaseToken)
	require.Equal(t, "lease expired", queries.claimParams.LeaseExpiredError)
}

func TestRepositoryClaimsUseUniqueLeaseTokens(t *testing.T) {
	queries := &reliabilityQueriesStub{}
	repo := NewUnloadExcelRepository(nil, queries, nil)

	first, err := repo.ClaimNextUnloadRequest(t.Context(), "worker-1", time.Minute, 3, 100, "lease expired")
	require.NoError(t, err)
	second, err := repo.ClaimNextUnloadRequest(t.Context(), "worker-1", time.Minute, 3, 100, "lease expired")
	require.NoError(t, err)

	require.NotEmpty(t, first.LeaseToken)
	require.NotEmpty(t, second.LeaseToken)
	require.NotEqual(t, first.LeaseToken, second.LeaseToken)
	require.Equal(t, second.LeaseToken, queries.claimParams.LeaseToken)
}

func TestRepositoryCreationNotificationUsesIndependentLeaseAndRetry(t *testing.T) {
	queries := &reliabilityQueriesStub{}
	repo := NewUnloadExcelRepository(nil, queries, nil)

	notification, err := repo.ClaimNextUnloadCreationNotification(
		t.Context(),
		"notification-worker",
		2*time.Minute,
	)
	require.NoError(t, err)
	require.Equal(t, int64(42), notification.Unload.ID)
	require.NotEmpty(t, notification.LeaseToken)
	require.Equal(t, "notification-worker", queries.notificationClaimParams.WorkerID)
	require.Equal(t, int32(120), queries.notificationClaimParams.LeaseDurationSeconds)

	failed, err := repo.FailUnloadCreationNotification(
		t.Context(),
		42,
		errors.New("telegram unavailable"),
		"notification-worker",
		notification.LeaseToken,
		45*time.Second,
	)
	require.NoError(t, err)
	require.True(t, failed)
	require.Equal(t, int32(45), queries.notificationFailParams.RetryDelaySeconds)
	require.Equal(t, "telegram unavailable", queries.notificationFailParams.LastError)
	require.Equal(t, notification.LeaseToken, queries.notificationFailParams.LeaseToken)
}

func TestRepositoryRenewPassesLeaseFence(t *testing.T) {
	queries := &reliabilityQueriesStub{}
	repo := NewUnloadExcelRepository(nil, queries, nil)

	ok, err := repo.RenewUnloadLease(t.Context(), 42, "worker-1", "lease-token", 17*time.Minute)

	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, int32(42), queries.renewParams.ID)
	require.Equal(t, "worker-1", queries.renewParams.WorkerID)
	require.Equal(t, "lease-token", queries.renewParams.LeaseToken)
	require.Equal(t, int32((17*time.Minute)/time.Second), queries.renewParams.LeaseDurationSeconds)
}

func TestRepositoryCompletionPassesLeaseOwnerAndReportsChange(t *testing.T) {
	queries := &reliabilityQueriesStub{}
	repo := NewUnloadExcelRepository(nil, queries, nil)

	changed, err := repo.CompleteUnload(t.Context(), 42, "https://files/report.xlsx", "worker-1", "lease-token")

	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, int32(42), queries.completeParams.ID)
	require.Equal(t, "worker-1", queries.completeParams.WorkerID)
	require.Equal(t, "lease-token", queries.completeParams.LeaseToken)
	require.Equal(t, int32(export.UnloadStatusInProgress), queries.completeParams.StatusInProgress)
}

func TestRepositoryCompletionReportsLostLease(t *testing.T) {
	queries := &reliabilityQueriesStub{completeErr: pgx.ErrNoRows}
	repo := NewUnloadExcelRepository(nil, queries, nil)

	changed, err := repo.CompleteUnload(t.Context(), 42, "https://files/report.xlsx", "worker-1", "lease-token")

	require.NoError(t, err)
	require.False(t, changed)
}

func TestBoundUnloadDiagnosticPreservesUTF8(t *testing.T) {
	diagnostic := "абв" + "🙂"
	bound := boundUnloadDiagnostic(diagnostic)
	require.Equal(t, diagnostic, bound)

	longDiagnostic := "x" + strings.Repeat("🙂", maxUnloadDiagnosticLength/4+1)
	bound = boundUnloadDiagnostic(longDiagnostic)
	require.True(t, len(bound) <= maxUnloadDiagnosticLength)
	require.True(t, utf8.ValidString(bound))
}

func TestRepositoryFailurePassesDeadLetterPolicyAndClearsError(t *testing.T) {
	queries := &reliabilityQueriesStub{}
	repo := NewUnloadExcelRepository(nil, queries, nil)
	expected := errors.New("export failed")

	status, changed, err := repo.FailUnload(t.Context(), 42, expected, "worker-1", "lease-token", 3, 10*time.Second)

	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, export.UnloadStatusCreated, status)
	require.Equal(t, int32(42), queries.failParams.ID)
	require.Equal(t, int32(export.UnloadStatusCreated), queries.failParams.StatusCreated)
	require.Equal(t, int32(export.UnloadStatusFailed), queries.failParams.StatusFailed)
	require.Equal(t, int32(export.UnloadStatusInProgress), queries.failParams.StatusInProgress)
	require.Equal(t, int32(3), queries.failParams.MaxAttempts)
	require.Equal(t, expected.Error(), queries.failParams.LastError)
	require.Equal(t, "lease-token", queries.failParams.LeaseToken)
	require.Equal(t, int32((10*time.Second)/time.Second), queries.failParams.RetryDelaySeconds)
}
