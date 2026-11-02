package exports

import (
	"context"
	"errors"
	"maps"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

// contractDSN names a PostgreSQL 18 database with every migration applied.
const contractDSN = "ADALQARAU_EXPORTS_INTEGRATION_DSN"

const (
	contractWorker      = "worker-a"
	contractOtherWorker = "worker-b"
	contractBucket      = "exports"
	contractKey         = "report.xlsx"
)

var contractOwner = export.AccessScope{UserID: 7, Login: "owner"}

// contractRepository is a Repository under test plus the means to pass time.
type contractRepository struct {
	Repository
	advance func(*testing.T, time.Duration)
}

// TestRepositoryContract holds the fake to the scenarios below.
func TestRepositoryContract(t *testing.T) {
	t.Parallel()

	runRepositoryContract(t, func(*testing.T) contractRepository {
		repo := newFakeRepository()
		return contractRepository{Repository: repo, advance: func(_ *testing.T, delay time.Duration) { repo.advance(delay) }}
	})
}

// TestRepositoryContractOnPostgres holds Store and its SQL to the same scenarios,
// which is what makes the fake a fair stand-in for it.
func TestRepositoryContractOnPostgres(t *testing.T) {
	dsn := os.Getenv(contractDSN)
	if dsn == "" {
		t.Skip(contractDSN + " is not set")
	}
	runRepositoryContract(t, func(t *testing.T) contractRepository { return newPostgresContractRepository(t, dsn) })
}

// newPostgresContractRepository gives a scenario its own copy of unload_requests
// in a private schema, because claims see every row in the table.
func newPostgresContractRepository(t *testing.T, dsn string, settings ...map[string]string) contractRepository {
	t.Helper()
	ctx := context.Background()
	schema := "exports_contract_" + strings.ReplaceAll(uuid.NewString(), "-", "")

	admin, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close(ctx) })
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, cleanupErr := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		assert.NoError(t, cleanupErr)
	})
	_, err = admin.Exec(ctx, "CREATE TABLE "+schema+".unload_requests (LIKE public.unload_requests INCLUDING ALL)")
	require.NoError(t, err)

	config, err := pgxpool.ParseConfig(dsn)
	require.NoError(t, err)
	config.ConnConfig.RuntimeParams["search_path"] = schema
	for _, extra := range settings {
		maps.Copy(config.ConnConfig.RuntimeParams, extra)
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	queries := db.New(pool)
	store := NewStore(pool, queries, func(tx pgx.Tx) Queries { return queries.WithTx(tx) })
	return contractRepository{Repository: store, advance: func(t *testing.T, delay time.Duration) {
		t.Helper()
		_, advanceErr := pool.Exec(ctx, shiftTimestampsBack, delay.Seconds())
		require.NoError(t, advanceErr)
	}}
}

// shiftTimestampsBack ages every timestamp a rule compares with NOW(), which to
// the queries is the same as time passing.
const shiftTimestampsBack = `
UPDATE unload_requests SET
	locked_at = locked_at - make_interval(secs => $1),
	retry_not_before = retry_not_before - make_interval(secs => $1),
	staging_created_at = staging_created_at - make_interval(secs => $1),
	staging_cleanup_retry_not_before = staging_cleanup_retry_not_before - make_interval(secs => $1),
	staging_cleanup_lease_expires_at = staging_cleanup_lease_expires_at - make_interval(secs => $1),
	publication_created_at = publication_created_at - make_interval(secs => $1),
	publication_cleanup_retry_not_before = publication_cleanup_retry_not_before - make_interval(secs => $1),
	publication_cleanup_lease_expires_at = publication_cleanup_lease_expires_at - make_interval(secs => $1),
	output_expires_at = output_expires_at - make_interval(secs => $1),
	created_notification_retry_not_before = created_notification_retry_not_before - make_interval(secs => $1),
	created_notification_lease_expires_at = created_notification_lease_expires_at - make_interval(secs => $1),
	failure_notification_retry_not_before = failure_notification_retry_not_before - make_interval(secs => $1),
	failure_notification_lease_expires_at = failure_notification_lease_expires_at - make_interval(secs => $1)`

// TestPublishOutlivesIdleInTransactionTimeoutOnPostgres publishes on a server
// that kills idle transactions, as infra/postgres/postgresql.conf does after five
// minutes. A copy takes longer than that on a large workbook.
func TestPublishOutlivesIdleInTransactionTimeoutOnPostgres(t *testing.T) {
	dsn := os.Getenv(contractDSN)
	if dsn == "" {
		t.Skip(contractDSN + " is not set")
	}
	const idleTimeout = 100 * time.Millisecond
	repo := newPostgresContractRepository(t, dsn, map[string]string{
		"idle_in_transaction_session_timeout": strconv.Itoa(int(idleTimeout / time.Millisecond)),
	})
	id := contractCreate(t, repo)
	unload := contractClaim(t, repo, contractWorker)

	published, err := contractPublishObject(t, repo, unload, func(context.Context) error {
		time.Sleep(5 * idleTimeout)
		return nil
	})

	require.NoError(t, err)
	assert.True(t, published)
	assert.Equal(t, export.UnloadStatusCompleted, contractStatus(t, repo, id))
}

func runRepositoryContract(t *testing.T, newRepository func(*testing.T) contractRepository) {
	t.Helper()
	scenarios := []struct {
		name string
		run  func(*testing.T, contractRepository)
	}{
		{"claims oldest first and leases it", contractClaimOrder},
		{"retries after the delay until attempts run out", contractRetries},
		{"a stale lease cannot touch the row", contractLeaseFence},
		{"dead-letters an abandoned exhausted row", contractDeadLetter},
		{"a dead letter owes its owner one notice", contractDeadLetterNotice},
		{"only a dead letter owes a notice", contractNoNoticeWithoutDeadLetter},
		{"claims by ID under the same rules", contractClaimByID},
		{"publishes and exposes the object", contractPublish},
		{"a lease lost during the copy does not publish", contractPublishFence},
		{"a copy longer than the lease completes when renewed", contractPublishRenewedDuringCopy},
		{"keeps a row with an unresolved publication out of claims", contractFailedPublish},
		{"reclaims stale staging objects", contractStagingCleanup},
		{"reconciles abandoned and committed publications", contractPublicationCleanup},
		{"tracks creation notifications separately", contractNotifications},
		{"scopes access", contractAccessScope},
	}
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) { scenario.run(t, newRepository(t)) })
	}
}

func contractCreate(t *testing.T, repo contractRepository, regions ...region.Region) int64 {
	t.Helper()
	id, err := repo.CreateUnload(t.Context(), export.Unload{
		Status: export.UnloadStatusCreated, Author: contractOwner.Login, OwnerUserID: contractOwner.UserID,
		Indicator: export.IndicatorContractDiff, Request: export.GetIndicatorFilter{Regions: regions},
	})
	require.NoError(t, err)
	return id
}

func contractTryClaim(t *testing.T, repo contractRepository, workerID string) (export.Unload, error) {
	t.Helper()
	return repo.ClaimNextUnloadRequest(
		t.Context(), workerID, UnloadLeaseDuration, UnloadMaxAttempts, UnloadDeadLetterBatchSize, UnloadLeaseExpiredDiagnostic,
	)
}

func contractClaim(t *testing.T, repo contractRepository, workerID string) export.Unload {
	t.Helper()
	unload, err := contractTryClaim(t, repo, workerID)
	require.NoError(t, err)
	return unload
}

func requireNoClaim(t *testing.T, repo contractRepository) {
	t.Helper()
	_, err := contractTryClaim(t, repo, contractWorker)
	require.ErrorIs(t, err, export.ErrNoPendingWork)
}

func contractFail(t *testing.T, repo contractRepository, unload export.Unload, workerID string) (export.Status, bool) {
	t.Helper()
	status, changed, err := repo.FailUnload(
		t.Context(), unload.ID, errors.New("attempt failed"), workerID, unload.LeaseToken, UnloadMaxAttempts, UnloadRetryDelay,
	)
	require.NoError(t, err)
	return status, changed
}

func contractStatus(t *testing.T, repo contractRepository, id int64) export.Status {
	t.Helper()
	unloads, err := repo.GetUnloadListByLogin(t.Context(), contractOwner.Login, contractOwner)
	require.NoError(t, err)
	for _, unload := range unloads {
		if unload.ID == id {
			return unload.Status
		}
	}
	require.FailNow(t, "unload is not listed", "id %d", id)
	return export.UnloadStatusUnknown
}

func contractClaimStaging(t *testing.T, repo contractRepository) (export.UnloadStagingCleanup, error) {
	t.Helper()
	return repo.ClaimNextUnloadStagingCleanup(t.Context(), contractOtherWorker, UnloadLeaseDuration, UnloadStagingCleanupLeaseDuration)
}

func contractClaimPublication(t *testing.T, repo contractRepository) (export.UnloadPublicationCleanup, error) {
	t.Helper()
	return repo.ClaimNextUnloadPublicationCleanup(t.Context(), contractOtherWorker, UnloadLeaseDuration, UnloadPublicationCleanupLeaseDuration)
}

func contractPublishObject(t *testing.T, repo contractRepository, unload export.Unload, publish func(context.Context) error) (bool, error) {
	t.Helper()
	return repo.PublishUnload(
		t.Context(), unload.ID, contractBucket, contractKey, contractWorker, unload.LeaseToken, UnloadLeaseDuration, publish,
	)
}

func contractClaimOrder(t *testing.T, repo contractRepository) {
	first := contractCreate(t, repo, region.Astana, region.Almaty)
	second := contractCreate(t, repo)

	claimed := contractClaim(t, repo, contractWorker)
	assert.Equal(t, first, claimed.ID)
	assert.Equal(t, export.UnloadStatusInProgress, claimed.Status)
	assert.Equal(t, contractOwner.Login, claimed.Author)
	assert.Equal(t, export.IndicatorContractDiff, claimed.Indicator)
	assert.Equal(t, region.Regions{region.Astana, region.Almaty}, claimed.Request.Regions)
	assert.NotEmpty(t, claimed.LeaseToken)

	next := contractClaim(t, repo, contractOtherWorker)
	assert.Equal(t, second, next.ID)
	assert.NotEqual(t, claimed.LeaseToken, next.LeaseToken)
	requireNoClaim(t, repo)
}

func contractRetries(t *testing.T, repo contractRepository) {
	id := contractCreate(t, repo)
	for attempt := 1; attempt < UnloadMaxAttempts; attempt++ {
		status, changed := contractFail(t, repo, contractClaim(t, repo, contractWorker), contractWorker)
		assert.True(t, changed)
		assert.Equal(t, export.UnloadStatusCreated, status)
		requireNoClaim(t, repo)
		repo.advance(t, UnloadRetryDelay)
	}

	status, changed := contractFail(t, repo, contractClaim(t, repo, contractWorker), contractWorker)
	assert.True(t, changed)
	assert.Equal(t, export.UnloadStatusFailed, status)
	repo.advance(t, UnloadRetryDelay)
	requireNoClaim(t, repo)
	assert.Equal(t, export.UnloadStatusFailed, contractStatus(t, repo, id))
}

func contractLeaseFence(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)
	stale := contractClaim(t, repo, contractWorker)

	renewed, err := repo.RenewUnloadLease(ctx, id, contractWorker, "wrong-token", UnloadLeaseDuration)
	require.NoError(t, err)
	assert.False(t, renewed)
	renewed, err = repo.RenewUnloadLease(ctx, id, contractWorker, stale.LeaseToken, UnloadLeaseDuration)
	require.NoError(t, err)
	assert.True(t, renewed)
	_, changed := contractFail(t, repo, stale, contractOtherWorker)
	assert.False(t, changed)

	repo.advance(t, UnloadLeaseDuration)
	renewed, err = repo.RenewUnloadLease(ctx, id, contractWorker, stale.LeaseToken, UnloadLeaseDuration)
	require.NoError(t, err)
	assert.False(t, renewed, "an expired lease cannot be renewed")
	published, err := contractPublishObject(t, repo, stale, func(context.Context) error {
		t.Error("an expired lease must not publish")
		return nil
	})
	require.NoError(t, err)
	assert.False(t, published)

	current := contractClaim(t, repo, contractOtherWorker)
	assert.NotEqual(t, stale.LeaseToken, current.LeaseToken)
	_, changed = contractFail(t, repo, stale, contractWorker)
	assert.False(t, changed)
	require.Error(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, contractKey, contractWorker, stale.LeaseToken))
	require.NoError(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, contractKey, contractOtherWorker, current.LeaseToken))
	assert.Equal(t, export.UnloadStatusInProgress, contractStatus(t, repo, id))
}

func contractDeadLetter(t *testing.T, repo contractRepository) {
	id := contractCreate(t, repo)
	for range UnloadMaxAttempts {
		contractClaim(t, repo, contractWorker)
		repo.advance(t, UnloadLeaseDuration)
	}

	requireNoClaim(t, repo)
	assert.Equal(t, export.UnloadStatusFailed, contractStatus(t, repo, id))
}

func contractAbandon(t *testing.T, repo contractRepository) int64 {
	t.Helper()
	id := contractCreate(t, repo)
	for range UnloadMaxAttempts {
		contractClaim(t, repo, contractWorker)
		repo.advance(t, UnloadLeaseDuration)
	}
	requireNoClaim(t, repo)
	return id
}

func contractClaimNotice(t *testing.T, repo contractRepository, workerID string) (export.UnloadCreationNotification, error) {
	t.Helper()
	return repo.ClaimNextUnloadFailureNotification(
		t.Context(), workerID, UnloadCreationNotificationLeaseDuration, UnloadFailureNotificationMaxAttempts,
	)
}

func contractDeadLetterNotice(t *testing.T, repo contractRepository) {
	id := contractAbandon(t, repo)

	notice, err := contractClaimNotice(t, repo, contractWorker)
	require.NoError(t, err)
	assert.Equal(t, id, notice.Unload.ID)
	assert.Equal(t, export.UnloadStatusFailed, notice.Unload.Status)
	assert.Equal(t, contractOwner.Login, notice.Unload.Author)

	_, err = contractClaimNotice(t, repo, contractOtherWorker)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "a live lease holds the notice")

	failed, err := repo.FailUnloadFailureNotification(
		t.Context(), id, errors.New("telegram is down"), contractWorker, notice.LeaseToken, time.Minute,
	)
	require.NoError(t, err)
	require.True(t, failed)
	_, err = contractClaimNotice(t, repo, contractOtherWorker)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "a failed send waits for its retry")

	repo.advance(t, time.Minute)
	notice, err = contractClaimNotice(t, repo, contractWorker)
	require.NoError(t, err)

	repo.advance(t, UnloadCreationNotificationLeaseDuration)
	stolen, err := contractClaimNotice(t, repo, contractOtherWorker)
	require.NoError(t, err, "a crashed sender's lease expires")
	completed, err := repo.CompleteUnloadFailureNotification(t.Context(), id, contractWorker, notice.LeaseToken)
	require.NoError(t, err)
	assert.False(t, completed, "the stale lease cannot complete it")

	completed, err = repo.CompleteUnloadFailureNotification(t.Context(), id, contractOtherWorker, stolen.LeaseToken)
	require.NoError(t, err)
	require.True(t, completed)
	repo.advance(t, 24*time.Hour)
	_, err = contractClaimNotice(t, repo, contractWorker)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "told once")
}

func contractNoNoticeWithoutDeadLetter(t *testing.T, repo contractRepository) {
	id := contractCreate(t, repo)
	for range UnloadMaxAttempts {
		unload := contractClaim(t, repo, contractWorker)
		_, changed, err := repo.FailUnload(
			t.Context(), id, errors.New("failed"), contractWorker, unload.LeaseToken, UnloadMaxAttempts, 0,
		)
		require.NoError(t, err)
		require.True(t, changed)
	}
	assert.Equal(t, export.UnloadStatusFailed, contractStatus(t, repo, id))
	_, err := contractClaimNotice(t, repo, contractWorker)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the worker that failed it told the owner")
}

func contractClaimByID(t *testing.T, repo contractRepository) {
	claim := func(id int64, workerID string) (export.Unload, error) {
		return repo.ClaimUnloadRequestByID(
			t.Context(), id, workerID, UnloadLeaseDuration, UnloadMaxAttempts, UnloadLeaseExpiredDiagnostic,
		)
	}
	contractCreate(t, repo)
	id := contractCreate(t, repo)

	claimed, err := claim(id, contractWorker)
	require.NoError(t, err)
	assert.Equal(t, id, claimed.ID)
	assert.NotEmpty(t, claimed.LeaseToken)
	_, err = claim(id, contractOtherWorker)
	require.ErrorIs(t, err, pgx.ErrNoRows, "a live lease must hold")
	_, err = claim(id+1000, contractWorker)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	for range UnloadMaxAttempts - 1 {
		repo.advance(t, UnloadLeaseDuration)
		_, err = claim(id, contractOtherWorker)
		require.NoError(t, err)
	}
	repo.advance(t, UnloadLeaseDuration)
	_, err = claim(id, contractWorker)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	assert.Equal(t, export.UnloadStatusFailed, contractStatus(t, repo, id))
	repo.advance(t, UnloadLeaseDuration)
	_, err = claim(id, contractWorker)
	require.ErrorIs(t, err, pgx.ErrNoRows)
}

// A copy can take as long as a transfer. It must not be able to outlive the
// fence: a lease lost while it runs leaves the row incomplete.
func contractPublishFence(t *testing.T, repo contractRepository) {
	for _, lost := range []struct {
		name string
		lose func(*testing.T, int64)
	}{
		{"the lease expires", func(t *testing.T, _ int64) { repo.advance(t, UnloadLeaseDuration) }},
		{"the owner cancels", func(t *testing.T, id int64) {
			require.NoError(t, repo.CancelUnload(t.Context(), id, contractOwner))
		}},
	} {
		contractCreate(t, repo)
		// An abandoned row of the case before may be the one claimed.
		unload := contractClaim(t, repo, contractWorker)
		id := unload.ID
		published, err := contractPublishObject(t, repo, unload, func(context.Context) error {
			lost.lose(t, id)
			return nil
		})
		require.NoError(t, err, lost.name)
		assert.False(t, published, lost.name)
		assert.NotEqual(t, export.UnloadStatusCompleted, contractStatus(t, repo, id), lost.name)
		_, err = repo.GetDownloadObject(t.Context(), id, contractOwner)
		require.Error(t, err, "%s: no download without a completed row", lost.name)
	}

	contractCreate(t, repo)
	unload := contractClaim(t, repo, contractWorker)
	repo.advance(t, UnloadLeaseDuration)
	published, err := contractPublishObject(t, repo, unload, func(context.Context) error {
		t.Error("a lost lease must not copy")
		return nil
	})
	require.NoError(t, err)
	assert.False(t, published)
}

// A worker keeps renewing its lease while it copies, so a copy longer than the
// lease still completes.
func contractPublishRenewedDuringCopy(t *testing.T, repo contractRepository) {
	id := contractCreate(t, repo)
	unload := contractClaim(t, repo, contractWorker)
	published, err := contractPublishObject(t, repo, unload, func(ctx context.Context) error {
		repo.advance(t, UnloadLeaseDuration/2)
		renewed, renewErr := repo.RenewUnloadLease(ctx, id, contractWorker, unload.LeaseToken, UnloadLeaseDuration)
		require.NoError(t, renewErr)
		require.True(t, renewed, "a copy must not hold the row against the renewal")
		repo.advance(t, UnloadLeaseDuration/2+time.Minute)
		return nil
	})
	require.NoError(t, err)
	assert.True(t, published)
	assert.Equal(t, export.UnloadStatusCompleted, contractStatus(t, repo, id))
}

func contractPublish(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)
	unload := contractClaim(t, repo, contractWorker)
	const stagingKey, token = ".staging/report", "publication-token"
	require.NoError(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, stagingKey, contractWorker, unload.LeaseToken))
	require.Error(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, stagingKey, contractWorker, unload.LeaseToken))
	require.NoError(t, repo.RecordUnloadPublicationObject(ctx, id, contractBucket, contractKey, token, contractWorker, unload.LeaseToken))
	require.Error(t, repo.RecordUnloadPublicationObject(ctx, id, contractBucket, contractKey, token, contractWorker, unload.LeaseToken))

	publishes := 0
	published, err := contractPublishObject(t, repo, unload, func(context.Context) error {
		publishes++
		return nil
	})

	require.NoError(t, err)
	assert.True(t, published)
	assert.Equal(t, 1, publishes)
	assert.Equal(t, export.UnloadStatusCompleted, contractStatus(t, repo, id))
	object, err := repo.GetDownloadObject(ctx, id, contractOwner)
	require.NoError(t, err)
	assert.Equal(t, contractBucket, object.Bucket)
	assert.Equal(t, contractKey, object.Key)
	assert.Less(t, time.Until(object.ExpiresAt), export.UnloadObjectLifetimeDays*24*time.Hour,
		"storage's sweep of abandoned attempts must not reach a completed row's object")
	assert.True(t, object.ExpiresAt.After(time.Now().Add(DownloadURLTTL-time.Hour)))

	require.Error(t, repo.ClearUnloadPublicationObject(ctx, id, contractKey, "wrong-token", contractWorker, unload.LeaseToken))
	require.NoError(t, repo.ClearUnloadPublicationObject(ctx, id, contractKey, token, contractWorker, unload.LeaseToken))
	require.Error(t, repo.ClearUnloadStagingObject(ctx, id, stagingKey, contractWorker, "wrong-token"))
	require.NoError(t, repo.ClearUnloadStagingObject(ctx, id, stagingKey, contractWorker, unload.LeaseToken))
	_, err = contractClaimPublication(t, repo)
	require.ErrorIs(t, err, export.ErrNoPendingWork)

	repo.advance(t, DownloadURLTTL)
	_, err = repo.GetDownloadObject(ctx, id, contractOwner)
	require.ErrorIs(t, err, export.ErrUnloadNotFound, "an expired object is not downloadable")
}

func contractFailedPublish(t *testing.T, repo contractRepository) {
	id := contractCreate(t, repo)
	unload := contractClaim(t, repo, contractWorker)
	require.NoError(t, repo.RecordUnloadPublicationObject(
		t.Context(), id, contractBucket, contractKey, "publication-token", contractWorker, unload.LeaseToken,
	))
	publishErr := errors.New("copy failed")

	published, err := contractPublishObject(t, repo, unload, func(context.Context) error { return publishErr })

	require.ErrorIs(t, err, publishErr)
	assert.False(t, published)
	assert.Equal(t, export.UnloadStatusInProgress, contractStatus(t, repo, id))
	status, changed := contractFail(t, repo, unload, contractWorker)
	assert.True(t, changed)
	assert.Equal(t, export.UnloadStatusCreated, status)
	repo.advance(t, UnloadRetryDelay)
	requireNoClaim(t, repo)
}

func contractStagingCleanup(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)
	unload := contractClaim(t, repo, contractWorker)
	const stagingKey = ".staging/report"
	require.NoError(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, stagingKey, contractWorker, unload.LeaseToken))
	_, err := contractClaimStaging(t, repo)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "a live worker keeps its staging object")

	repo.advance(t, UnloadLeaseDuration)
	requireNoClaim(t, repo)
	cleanup, err := contractClaimStaging(t, repo)
	require.NoError(t, err)
	assert.Equal(t, id, cleanup.UnloadID)
	assert.Equal(t, contractBucket, cleanup.Bucket)
	assert.Equal(t, stagingKey, cleanup.Key)
	assert.NotEmpty(t, cleanup.LeaseToken)
	_, err = contractClaimStaging(t, repo)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the cleanup lease must hold")

	require.Error(t, repo.FailUnloadStagingCleanup(ctx, cleanup, contractWorker, errors.New("delete failed"), UnloadStagingCleanupRetryDelay))
	require.NoError(t, repo.FailUnloadStagingCleanup(ctx, cleanup, contractOtherWorker, errors.New("delete failed"), UnloadStagingCleanupRetryDelay))
	_, err = contractClaimStaging(t, repo)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the retry must wait for its delay")

	repo.advance(t, UnloadStagingCleanupRetryDelay)
	cleanup, err = contractClaimStaging(t, repo)
	require.NoError(t, err)
	require.Error(t, repo.CompleteUnloadStagingCleanup(ctx, cleanup, contractWorker))
	require.NoError(t, repo.CompleteUnloadStagingCleanup(ctx, cleanup, contractOtherWorker))
	_, err = contractClaimStaging(t, repo)
	require.ErrorIs(t, err, export.ErrNoPendingWork)

	assert.Equal(t, id, contractClaim(t, repo, contractWorker).ID, "a resolved row can be retried")
}

func contractPublicationCleanup(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)
	unload := contractClaim(t, repo, contractWorker)
	const token = "publication-token"
	require.NoError(t, repo.RecordUnloadPublicationObject(ctx, id, contractBucket, contractKey, token, contractWorker, unload.LeaseToken))
	_, err := contractClaimPublication(t, repo)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "a live worker keeps its publication")

	repo.advance(t, UnloadLeaseDuration)
	cleanup, err := contractClaimPublication(t, repo)
	require.NoError(t, err)
	assert.Equal(t, id, cleanup.UnloadID)
	assert.Equal(t, export.UnloadStatusInProgress, cleanup.Status)
	assert.Equal(t, contractBucket, cleanup.Bucket)
	assert.Equal(t, contractKey, cleanup.Key)
	assert.Equal(t, token, cleanup.PublicationToken)
	assert.Equal(t, int32(1), cleanup.Attempts)
	_, err = contractClaimPublication(t, repo)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the cleanup lease must hold")

	_, err = repo.FailUnloadPublicationCleanup(ctx, cleanup, contractWorker, errors.New("inspect failed"), UnloadPublicationCleanupRetryDelay)
	require.Error(t, err)
	failure, err := repo.FailUnloadPublicationCleanup(ctx, cleanup, contractOtherWorker, errors.New("inspect failed"), UnloadPublicationCleanupRetryDelay)
	require.NoError(t, err)
	assert.Equal(t, int32(1), failure.Attempts)
	assert.False(t, failure.NextRetryAt.IsZero())
	_, err = contractClaimPublication(t, repo)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the retry must wait for its delay")

	repo.advance(t, UnloadPublicationCleanupRetryDelay)
	cleanup, err = contractClaimPublication(t, repo)
	require.NoError(t, err)
	assert.Equal(t, int32(2), cleanup.Attempts)
	require.Error(t, repo.CompleteUnloadPublicationCleanup(ctx, cleanup, contractWorker))
	require.NoError(t, repo.CompleteUnloadPublicationCleanup(ctx, cleanup, contractOtherWorker))

	// A worker can crash after committing and before clearing its record.
	committed := contractCreate(t, repo)
	repo.advance(t, UnloadLeaseDuration)
	unload = contractClaim(t, repo, contractWorker)
	if unload.ID == id {
		unload = contractClaim(t, repo, contractWorker)
	}
	require.Equal(t, committed, unload.ID)
	require.NoError(t, repo.RecordUnloadPublicationObject(ctx, committed, contractBucket, contractKey, token, contractWorker, unload.LeaseToken))
	published, err := contractPublishObject(t, repo, unload, func(context.Context) error { return nil })
	require.NoError(t, err)
	require.True(t, published)
	cleanup, err = contractClaimPublication(t, repo)
	require.NoError(t, err)
	assert.Equal(t, committed, cleanup.UnloadID)
	assert.Equal(t, export.UnloadStatusCompleted, cleanup.Status)
}

func contractNotifications(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)
	claim := func(workerID string) (export.UnloadCreationNotification, error) {
		return repo.ClaimNextUnloadCreationNotification(ctx, workerID, UnloadCreationNotificationLeaseDuration)
	}

	notification, err := claim(contractWorker)
	require.NoError(t, err)
	assert.Equal(t, id, notification.Unload.ID)
	assert.NotEmpty(t, notification.LeaseToken)
	_, err = claim(contractOtherWorker)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the notification lease must hold")

	failed, err := repo.FailUnloadCreationNotification(
		ctx, id, errors.New("send failed"), contractWorker, "wrong-token", UnloadCreationNotificationRetryDelay,
	)
	require.NoError(t, err)
	assert.False(t, failed)
	failed, err = repo.FailUnloadCreationNotification(
		ctx, id, errors.New("send failed"), contractWorker, notification.LeaseToken, UnloadCreationNotificationRetryDelay,
	)
	require.NoError(t, err)
	assert.True(t, failed)
	_, err = claim(contractWorker)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the retry must wait for its delay")
	assert.Equal(t, export.UnloadStatusCreated, contractStatus(t, repo, id), "a notification never touches the export")

	repo.advance(t, UnloadCreationNotificationRetryDelay)
	abandoned, err := claim(contractWorker)
	require.NoError(t, err)
	repo.advance(t, UnloadCreationNotificationLeaseDuration)
	notification, err = claim(contractOtherWorker)
	require.NoError(t, err, "an expired notification lease can be taken over")

	completed, err := repo.CompleteUnloadCreationNotification(ctx, id, contractWorker, abandoned.LeaseToken)
	require.NoError(t, err)
	assert.False(t, completed)
	completed, err = repo.CompleteUnloadCreationNotification(ctx, id, contractOtherWorker, notification.LeaseToken)
	require.NoError(t, err)
	assert.True(t, completed)
	completed, err = repo.CompleteUnloadCreationNotification(ctx, id, contractOtherWorker, notification.LeaseToken)
	require.NoError(t, err)
	assert.False(t, completed)
	_, err = claim(contractWorker)
	require.ErrorIs(t, err, export.ErrNoPendingWork)
}

func contractAccessScope(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	stranger := export.AccessScope{UserID: 8, Login: "stranger"}
	regionalAdmin := export.AccessScope{UserID: 9, Login: "regional", AdminOverride: true, RegionIDs: []int32{int32(region.Astana)}}
	otherAdmin := export.AccessScope{UserID: 10, Login: "other", AdminOverride: true, RegionIDs: []int32{int32(region.Almaty)}}
	allRegionsAdmin := export.AccessScope{UserID: 11, Login: "all", AdminOverride: true, AllRegions: true}

	_, err := repo.CreateUnload(ctx, export.Unload{Status: export.UnloadStatusCreated})
	require.ErrorContains(t, err, "owner user ID is required")

	id := contractCreate(t, repo, region.Astana)
	listed := func(unloads []export.Unload, listErr error) []int64 {
		t.Helper()
		require.NoError(t, listErr)
		ids := make([]int64, 0, len(unloads))
		for _, unload := range unloads {
			ids = append(ids, unload.ID)
		}
		return ids
	}

	assert.Empty(t, listed(repo.GetUnloadList(ctx, contractOwner)), "the full list is for admins")
	assert.Equal(t, []int64{id}, listed(repo.GetUnloadList(ctx, regionalAdmin)))
	assert.Empty(t, listed(repo.GetUnloadList(ctx, otherAdmin)))
	assert.Equal(t, []int64{id}, listed(repo.GetUnloadList(ctx, allRegionsAdmin)))
	assert.Equal(t, []int64{id}, listed(repo.GetUnloadListByLogin(ctx, contractOwner.Login, contractOwner)))
	assert.Empty(t, listed(repo.GetUnloadListByLogin(ctx, stranger.Login, stranger)))
	assert.Equal(t, []int64{id}, listed(repo.GetUnloadListByLogin(ctx, contractOwner.Login, regionalAdmin)))
	assert.Empty(t, listed(repo.GetUnloadListByLogin(ctx, contractOwner.Login, otherAdmin)))

	require.ErrorIs(t, repo.CancelUnload(ctx, id, stranger), export.ErrUnloadNotFound)
	require.ErrorIs(t, repo.CancelUnload(ctx, id, otherAdmin), export.ErrUnloadNotFound)
	assert.Equal(t, export.UnloadStatusCreated, contractStatus(t, repo, id))

	unload := contractClaim(t, repo, contractWorker)
	published, err := contractPublishObject(t, repo, unload, func(context.Context) error { return nil })
	require.NoError(t, err)
	require.True(t, published)
	require.ErrorIs(t, repo.CancelUnload(ctx, id, contractOwner), export.ErrUnloadNotFound, "a finished unload cannot be canceled")
	_, err = repo.GetDownloadObject(ctx, id, stranger)
	require.ErrorIs(t, err, export.ErrUnloadNotFound)
	_, err = repo.GetDownloadObject(ctx, id, otherAdmin)
	require.ErrorIs(t, err, export.ErrUnloadNotFound)
	_, err = repo.GetDownloadObject(ctx, id, regionalAdmin)
	require.NoError(t, err)

	second := contractCreate(t, repo, region.Astana)
	require.NoError(t, repo.CancelUnload(ctx, second, regionalAdmin))
	assert.Equal(t, export.UnloadStatusCanceled, contractStatus(t, repo, second))
	require.ErrorIs(t, repo.CancelUnload(ctx, second, contractOwner), export.ErrUnloadNotFound)
	requireNoClaim(t, repo)
}
