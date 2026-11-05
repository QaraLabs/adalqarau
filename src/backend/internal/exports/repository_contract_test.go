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
	contractBucket = "exports"
	contractKey    = "report.xlsx"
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
// in a private schema, so that the reconciliation queries see only its rows.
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
	staging_created_at = staging_created_at - make_interval(secs => $1),
	staging_cleanup_retry_not_before = staging_cleanup_retry_not_before - make_interval(secs => $1),
	publication_created_at = publication_created_at - make_interval(secs => $1),
	publication_cleanup_retry_not_before = publication_cleanup_retry_not_before - make_interval(secs => $1),
	output_expires_at = output_expires_at - make_interval(secs => $1)`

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
	unload := contractClaim(t, repo, id)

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
		{"records a request together with its work", contractCreateSchedules},
		{"claims a waiting or unfinished request with a fresh token", contractClaimRequest},
		{"a failed attempt waits; a final one fails and owes a notice", contractFailAttempt},
		{"a fenced attempt cannot touch the row", contractLeaseFence},
		{"fails requests abandoned in progress", contractAbandoned},
		{"publishes and exposes the object", contractPublish},
		{"a fence lost during the copy does not publish", contractPublishFence},
		{"hands a failed publication to the next attempt", contractFailedPublish},
		{"reconciles staging objects no attempt holds", contractStagingCleanup},
		{"reconciles abandoned and committed publications", contractPublicationCleanup},
		{"tracks creation notifications separately", contractNotifications},
		{"scopes access", contractAccessScope},
	}
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) { scenario.run(t, newRepository(t)) })
	}
}

// contractNoWork schedules nothing.
func contractNoWork(context.Context, pgx.Tx, int64) error { return nil }

// contractScheduled records what a scenario scheduled.
type contractScheduled struct{ ids []int64 }

func (s *contractScheduled) schedule(_ context.Context, _ pgx.Tx, id int64) error {
	s.ids = append(s.ids, id)
	return nil
}

func contractCreate(t *testing.T, repo contractRepository, regions ...region.Region) int64 {
	t.Helper()
	id, err := repo.CreateUnload(t.Context(), export.Unload{
		Status: export.UnloadStatusCreated, Author: contractOwner.Login, OwnerUserID: contractOwner.UserID,
		Indicator: export.IndicatorContractDiff, Request: export.GetIndicatorFilter{Regions: regions},
	}, contractNoWork)
	require.NoError(t, err)
	return id
}

func contractClaim(t *testing.T, repo contractRepository, id int64) export.Unload {
	t.Helper()
	attempt, err := repo.ClaimUnload(t.Context(), id)
	require.NoError(t, err)
	return attempt.Unload
}

func requireNoClaim(t *testing.T, repo contractRepository, id int64) {
	t.Helper()
	_, err := repo.ClaimUnload(t.Context(), id)
	require.ErrorIs(t, err, export.ErrNoPendingWork)
}

func contractFail(t *testing.T, repo contractRepository, unload export.Unload, final bool, notify Scheduler) bool {
	t.Helper()
	changed, err := repo.FailUnload(t.Context(), unload.ID, unload.LeaseToken, errors.New("attempt failed"), final, notify)
	require.NoError(t, err)
	return changed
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

func contractPublishObject(t *testing.T, repo contractRepository, unload export.Unload, publish func(context.Context) error) (bool, error) {
	t.Helper()
	return repo.PublishUnload(t.Context(), unload.ID, contractBucket, contractKey, unload.LeaseToken, publish)
}

func contractCreateSchedules(t *testing.T, repo contractRepository) {
	scheduled := &contractScheduled{}
	id, err := repo.CreateUnload(t.Context(), export.Unload{
		Status: export.UnloadStatusCreated, Author: contractOwner.Login, OwnerUserID: contractOwner.UserID,
	}, scheduled.schedule)
	require.NoError(t, err)
	assert.Equal(t, []int64{id}, scheduled.ids)

	refused := errors.New("queue is down")
	_, err = repo.CreateUnload(t.Context(), export.Unload{
		Status: export.UnloadStatusCreated, Author: contractOwner.Login, OwnerUserID: contractOwner.UserID,
	}, func(context.Context, pgx.Tx, int64) error { return refused })
	require.ErrorIs(t, err, refused)
	unloads, err := repo.GetUnloadListByLogin(t.Context(), contractOwner.Login, contractOwner)
	require.NoError(t, err)
	require.Len(t, unloads, 1, "a request whose work was refused is not recorded")
}

func contractClaimRequest(t *testing.T, repo contractRepository) {
	id := contractCreate(t, repo, region.Astana, region.Almaty)
	other := contractCreate(t, repo)

	claimed := contractClaim(t, repo, id)
	assert.Equal(t, id, claimed.ID)
	assert.Equal(t, export.UnloadStatusInProgress, claimed.Status)
	assert.Equal(t, contractOwner.Login, claimed.Author)
	assert.Equal(t, export.IndicatorContractDiff, claimed.Indicator)
	assert.Equal(t, region.Regions{region.Astana, region.Almaty}, claimed.Request.Regions)
	assert.NotEmpty(t, claimed.LeaseToken)
	assert.Equal(t, export.UnloadStatusCreated, contractStatus(t, repo, other), "a claim takes only its request")

	// River retries a job whose attempt died; the retry takes the row over.
	retried := contractClaim(t, repo, id)
	assert.NotEqual(t, claimed.LeaseToken, retried.LeaseToken)
	requireNoClaim(t, repo, id+1000)
}

func contractFailAttempt(t *testing.T, repo contractRepository) {
	id := contractCreate(t, repo)
	scheduled := &contractScheduled{}

	assert.True(t, contractFail(t, repo, contractClaim(t, repo, id), false, scheduled.schedule))
	assert.Equal(t, export.UnloadStatusCreated, contractStatus(t, repo, id))
	assert.Empty(t, scheduled.ids, "a retry is not a failure yet")
	_, err := repo.GetUnloadFailureNotification(t.Context(), id)
	require.ErrorIs(t, err, export.ErrNoPendingWork)

	// A final failure whose notice cannot be scheduled is not recorded.
	refused := errors.New("queue is down")
	unload := contractClaim(t, repo, id)
	_, err = repo.FailUnload(t.Context(), id, unload.LeaseToken, errors.New("attempt failed"), true,
		func(context.Context, pgx.Tx, int64) error { return refused })
	require.ErrorIs(t, err, refused)
	assert.Equal(t, export.UnloadStatusInProgress, contractStatus(t, repo, id))

	assert.True(t, contractFail(t, repo, unload, true, scheduled.schedule))
	assert.Equal(t, export.UnloadStatusFailed, contractStatus(t, repo, id))
	assert.Equal(t, []int64{id}, scheduled.ids)
	requireNoClaim(t, repo, id)

	notice, err := repo.GetUnloadFailureNotification(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, id, notice.ID)
	assert.Equal(t, export.UnloadStatusFailed, notice.Status)
	assert.Equal(t, contractOwner.Login, notice.Author)
	require.NoError(t, repo.CompleteUnloadFailureNotification(t.Context(), id))
	_, err = repo.GetUnloadFailureNotification(t.Context(), id)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "told once")
	require.NoError(t, repo.CompleteUnloadFailureNotification(t.Context(), id), "a repeat is harmless")
}

func contractLeaseFence(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)
	stale := contractClaim(t, repo, id)
	current := contractClaim(t, repo, id)

	assert.False(t, contractFail(t, repo, stale, true, contractNoWork))
	require.Error(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, contractKey, stale.LeaseToken))
	require.Error(t, repo.RecordUnloadPublicationObject(ctx, id, contractBucket, contractKey, "token", stale.LeaseToken))
	published, err := contractPublishObject(t, repo, stale, func(context.Context) error {
		t.Error("a fenced attempt must not publish")
		return nil
	})
	require.NoError(t, err)
	assert.False(t, published)

	require.NoError(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, contractKey, current.LeaseToken))
	assert.Equal(t, export.UnloadStatusInProgress, contractStatus(t, repo, id))

	require.NoError(t, repo.CancelUnload(ctx, id, contractOwner))
	assert.False(t, contractFail(t, repo, current, false, contractNoWork), "a cancellation fences the attempt out")
	assert.Equal(t, export.UnloadStatusCanceled, contractStatus(t, repo, id))
	requireNoClaim(t, repo, id)
}

func contractAbandoned(t *testing.T, repo contractRepository) {
	abandoned := contractCreate(t, repo)
	running := contractCreate(t, repo)
	waiting := contractCreate(t, repo)
	contractClaim(t, repo, abandoned)
	repo.advance(t, UnloadAbandonedAfter)
	contractClaim(t, repo, running)
	scheduled := &contractScheduled{}

	ids, err := repo.FailAbandonedUnloads(t.Context(), UnloadAbandonedAfter, UnloadAbandonedDiagnostic, scheduled.schedule)

	require.NoError(t, err)
	assert.Equal(t, []int64{abandoned}, ids)
	assert.Equal(t, []int64{abandoned}, scheduled.ids)
	assert.Equal(t, export.UnloadStatusFailed, contractStatus(t, repo, abandoned))
	assert.Equal(t, export.UnloadStatusInProgress, contractStatus(t, repo, running))
	assert.Equal(t, export.UnloadStatusCreated, contractStatus(t, repo, waiting))
	_, err = repo.GetUnloadFailureNotification(t.Context(), abandoned)
	require.NoError(t, err)
}

// A copy can take as long as a transfer. It must not be able to outlive the
// fence: an attempt fenced out while it runs leaves the row incomplete.
func contractPublishFence(t *testing.T, repo contractRepository) {
	for _, lost := range []struct {
		name string
		lose func(*testing.T, int64)
	}{
		{"a newer attempt claims the row", func(t *testing.T, id int64) { contractClaim(t, repo, id) }},
		{"the owner cancels", func(t *testing.T, id int64) {
			require.NoError(t, repo.CancelUnload(t.Context(), id, contractOwner))
		}},
	} {
		id := contractCreate(t, repo)
		unload := contractClaim(t, repo, id)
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
}

func contractPublish(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)
	unload := contractClaim(t, repo, id)
	const stagingKey, token = ".staging/report", "publication-token"
	require.NoError(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, stagingKey, unload.LeaseToken))
	require.Error(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, stagingKey, unload.LeaseToken))
	require.NoError(t, repo.RecordUnloadPublicationObject(ctx, id, contractBucket, contractKey, token, unload.LeaseToken))
	require.Error(t, repo.RecordUnloadPublicationObject(ctx, id, contractBucket, contractKey, token, unload.LeaseToken))
	_, err := repo.NextUnloadStagingCleanup(ctx)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the attempt keeps its staging object")
	_, err = repo.NextUnloadPublicationCleanup(ctx)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the attempt keeps its publication")

	publishes := 0
	published, err := contractPublishObject(t, repo, unload, func(context.Context) error {
		publishes++
		return nil
	})

	require.NoError(t, err)
	assert.True(t, published)
	assert.Equal(t, 1, publishes)
	assert.Equal(t, export.UnloadStatusCompleted, contractStatus(t, repo, id))
	requireNoClaim(t, repo, id)
	object, err := repo.GetDownloadObject(ctx, id, contractOwner)
	require.NoError(t, err)
	assert.Equal(t, contractBucket, object.Bucket)
	assert.Equal(t, contractKey, object.Key)
	assert.Less(t, time.Until(object.ExpiresAt), export.UnloadObjectLifetimeDays*24*time.Hour,
		"storage's sweep of abandoned attempts must not reach a completed row's object")
	assert.True(t, object.ExpiresAt.After(time.Now().Add(DownloadURLTTL-time.Hour)))

	publication := export.UnloadPublicationCleanup{UnloadID: id, Key: contractKey, PublicationToken: "wrong-token"}
	cleared, err := repo.ClearUnloadPublicationObject(ctx, publication)
	require.NoError(t, err)
	assert.False(t, cleared)
	publication.PublicationToken = token
	cleared, err = repo.ClearUnloadPublicationObject(ctx, publication)
	require.NoError(t, err)
	assert.True(t, cleared)
	staging := export.UnloadStagingCleanup{UnloadID: id, Key: stagingKey, LeaseToken: "wrong-token"}
	cleared, err = repo.ClearUnloadStagingObject(ctx, staging)
	require.NoError(t, err)
	assert.False(t, cleared)
	staging.LeaseToken = unload.LeaseToken
	cleared, err = repo.ClearUnloadStagingObject(ctx, staging)
	require.NoError(t, err)
	assert.True(t, cleared)
	_, err = repo.NextUnloadPublicationCleanup(ctx)
	require.ErrorIs(t, err, export.ErrNoPendingWork)

	repo.advance(t, DownloadURLTTL)
	_, err = repo.GetDownloadObject(ctx, id, contractOwner)
	require.ErrorIs(t, err, export.ErrUnloadNotFound, "an expired object is not downloadable")
}

func contractFailedPublish(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)
	unload := contractClaim(t, repo, id)
	const stagingKey, token = ".staging/report", "publication-token"
	require.NoError(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, stagingKey, unload.LeaseToken))
	require.NoError(t, repo.RecordUnloadPublicationObject(ctx, id, contractBucket, contractKey, token, unload.LeaseToken))
	publishErr := errors.New("copy failed")

	published, err := contractPublishObject(t, repo, unload, func(context.Context) error { return publishErr })

	require.ErrorIs(t, err, publishErr)
	assert.False(t, published)
	assert.Equal(t, export.UnloadStatusInProgress, contractStatus(t, repo, id))
	assert.True(t, contractFail(t, repo, unload, false, contractNoWork))
	assert.Equal(t, export.UnloadStatusCreated, contractStatus(t, repo, id))

	next, err := repo.ClaimUnload(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, &export.UnloadStagingCleanup{
		UnloadID: id, Bucket: contractBucket, Key: stagingKey, LeaseToken: unload.LeaseToken,
	}, next.LeftoverStaging)
	assert.Equal(t, &export.UnloadPublicationCleanup{
		UnloadID: id, Status: export.UnloadStatusInProgress, Bucket: contractBucket, Key: contractKey,
		PublicationToken: token,
	}, next.LeftoverPublication)
}

func contractStagingCleanup(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)
	earlier := contractClaim(t, repo, id)
	const stagingKey = ".staging/report"
	require.NoError(t, repo.RecordUnloadStagingObject(ctx, id, contractBucket, stagingKey, earlier.LeaseToken))
	_, err := repo.NextUnloadStagingCleanup(ctx)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "a running attempt keeps its staging object")

	contractClaim(t, repo, id)
	cleanup, err := repo.NextUnloadStagingCleanup(ctx)
	require.NoError(t, err)
	assert.Equal(t, export.UnloadStagingCleanup{
		UnloadID: id, Bucket: contractBucket, Key: stagingKey, LeaseToken: earlier.LeaseToken,
	}, cleanup)

	require.NoError(t, repo.FailUnloadStagingCleanup(ctx, cleanup, errors.New("delete failed"), UnloadStagingCleanupRetryDelay))
	_, err = repo.NextUnloadStagingCleanup(ctx)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the retry must wait for its delay")

	repo.advance(t, UnloadStagingCleanupRetryDelay)
	cleanup, err = repo.NextUnloadStagingCleanup(ctx)
	require.NoError(t, err)
	cleared, err := repo.ClearUnloadStagingObject(ctx, cleanup)
	require.NoError(t, err)
	assert.True(t, cleared)
	cleared, err = repo.ClearUnloadStagingObject(ctx, cleanup)
	require.NoError(t, err)
	assert.False(t, cleared, "a record is cleared once")
	_, err = repo.NextUnloadStagingCleanup(ctx)
	require.ErrorIs(t, err, export.ErrNoPendingWork)
}

func contractPublicationCleanup(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)
	unload := contractClaim(t, repo, id)
	const token = "publication-token"
	require.NoError(t, repo.RecordUnloadPublicationObject(ctx, id, contractBucket, contractKey, token, unload.LeaseToken))
	_, err := repo.NextUnloadPublicationCleanup(ctx)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "a running attempt keeps its publication")

	assert.True(t, contractFail(t, repo, unload, true, contractNoWork))
	cleanup, err := repo.NextUnloadPublicationCleanup(ctx)
	require.NoError(t, err)
	assert.Equal(t, export.UnloadPublicationCleanup{
		UnloadID: id, Status: export.UnloadStatusFailed, Bucket: contractBucket, Key: contractKey, PublicationToken: token,
	}, cleanup)

	failure, err := repo.FailUnloadPublicationCleanup(ctx, cleanup, errors.New("inspect failed"), UnloadPublicationCleanupRetryDelay)
	require.NoError(t, err)
	assert.Equal(t, int32(1), failure.Attempts)
	assert.False(t, failure.NextRetryAt.IsZero())
	_, err = repo.NextUnloadPublicationCleanup(ctx)
	require.ErrorIs(t, err, export.ErrNoPendingWork, "the retry must wait for its delay")

	repo.advance(t, UnloadPublicationCleanupRetryDelay)
	cleanup, err = repo.NextUnloadPublicationCleanup(ctx)
	require.NoError(t, err)
	assert.Equal(t, int32(1), cleanup.Attempts)
	cleared, err := repo.ClearUnloadPublicationObject(ctx, cleanup)
	require.NoError(t, err)
	assert.False(t, cleared, "only a completed row's publication is forgotten as committed")
	cleared, err = repo.CompleteUnloadPublicationCleanup(ctx, cleanup)
	require.NoError(t, err)
	assert.True(t, cleared)

	// An attempt can stop after committing and before clearing its record.
	committed := contractCreate(t, repo)
	unload = contractClaim(t, repo, committed)
	require.NoError(t, repo.RecordUnloadPublicationObject(ctx, committed, contractBucket, contractKey, token, unload.LeaseToken))
	published, err := contractPublishObject(t, repo, unload, func(context.Context) error { return nil })
	require.NoError(t, err)
	require.True(t, published)
	cleanup, err = repo.NextUnloadPublicationCleanup(ctx)
	require.NoError(t, err)
	assert.Equal(t, committed, cleanup.UnloadID)
	assert.Equal(t, export.UnloadStatusCompleted, cleanup.Status)
}

func contractNotifications(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	id := contractCreate(t, repo)

	notice, err := repo.GetUnloadCreationNotification(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, id, notice.ID)
	assert.Equal(t, contractOwner.Login, notice.Author)
	assert.Equal(t, export.IndicatorContractDiff, notice.Indicator)

	require.NoError(t, repo.CompleteUnloadCreationNotification(ctx, id))
	_, err = repo.GetUnloadCreationNotification(ctx, id)
	require.ErrorIs(t, err, export.ErrNoPendingWork)
	require.NoError(t, repo.CompleteUnloadCreationNotification(ctx, id), "a repeat is harmless")
	assert.Equal(t, export.UnloadStatusCreated, contractStatus(t, repo, id), "a notice never touches the export")
	_, err = repo.GetUnloadCreationNotification(ctx, id+1000)
	require.ErrorIs(t, err, export.ErrNoPendingWork)
}

func contractAccessScope(t *testing.T, repo contractRepository) {
	ctx := t.Context()
	stranger := export.AccessScope{UserID: 8, Login: "stranger"}
	regionalAdmin := export.AccessScope{UserID: 9, Login: "regional", AdminOverride: true, RegionIDs: []int32{int32(region.Astana)}}
	otherAdmin := export.AccessScope{UserID: 10, Login: "other", AdminOverride: true, RegionIDs: []int32{int32(region.Almaty)}}
	allRegionsAdmin := export.AccessScope{UserID: 11, Login: "all", AdminOverride: true, AllRegions: true}

	_, err := repo.CreateUnload(ctx, export.Unload{Status: export.UnloadStatusCreated}, contractNoWork)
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

	unload := contractClaim(t, repo, id)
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
	requireNoClaim(t, repo, second)
}
