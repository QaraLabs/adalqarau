package exports

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/jackc/pgx/v5"
)

// fakeRepository is an in-memory unload_requests table. It applies the fences of
// queries/unload_excel.sql, so a stale worker is refused here as it is in
// production. TestRepositoryContract runs the same scenarios against this fake
// and Store on PostgreSQL to keep the two from drifting apart.
//
// Time only moves through advance, so retry and lease rules are deterministic.
type fakeRepository struct {
	mu       sync.Mutex
	now      time.Time
	rows     map[int64]*fakeUnloadRow
	nextID   int64
	tokens   int
	journal  []string
	failAll  error
	failDone error // PublishUnload fails like this after the object was published.
}

type fakeUnloadRow struct {
	unload       export.Unload
	workerID     string
	lockedAt     time.Time
	attempts     int
	retryAt      time.Time
	lastError    string
	staging      *fakeObjectRecord
	publication  *fakeObjectRecord
	notification fakeNotification
	// failureNotice is what a dead-lettered row owes its owner; sent means none
	// is owed.
	failureNotice fakeNotification
}

// fakeObjectRecord is the durable record of an object a worker wrote, with the
// lease of whoever is cleaning it up.
type fakeObjectRecord struct {
	bucket, key, token   string
	workerID, leaseToken string
	createdAt            time.Time
	attempts             int32
	retryAt              time.Time
	cleanupWorker        string
	cleanupToken         string
	cleanupExpiresAt     time.Time
	lastError            string
}

type fakeNotification struct {
	sent       bool
	attempts   int
	retryAt    time.Time
	workerID   string
	leaseToken string
	expiresAt  time.Time
	lastError  string
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{now: time.Now().UTC(), rows: map[int64]*fakeUnloadRow{}, nextID: 1}
}

// seed stores rows as an earlier process left them. Their creation notification
// counts as sent; seedPendingNotification stores rows that still owe one.
func (r *fakeRepository) seed(unloads ...export.Unload) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, unload := range unloads {
		if unload.Status == export.UnloadStatusUnknown {
			unload.Status = export.UnloadStatusCreated
		}
		r.rows[unload.ID] = &fakeUnloadRow{
			unload: unload, notification: fakeNotification{sent: true}, failureNotice: fakeNotification{sent: true},
		}
		r.nextID = max(r.nextID, unload.ID+1)
	}
}

func (r *fakeRepository) seedPendingNotification(unloads ...export.Unload) {
	r.seed(unloads...)
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, unload := range unloads {
		r.rows[unload.ID].notification.sent = false
	}
}

// seedClaimed stores a row a worker already holds on its given attempt.
func (r *fakeRepository) seedClaimed(unload export.Unload, workerID string, attempt int) export.Unload {
	r.seed(unload)
	r.mu.Lock()
	defer r.mu.Unlock()
	row := r.rows[unload.ID]
	row.attempts = attempt - 1
	return r.claim(row, workerID)
}

// seedAbandoned stores a row whose worker stopped renewing its lease on the given attempt.
func (r *fakeRepository) seedAbandoned(unload export.Unload, attempt int) {
	r.seedClaimed(unload, "gone-worker", attempt)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[unload.ID].lockedAt = r.now.Add(-UnloadLeaseDuration)
}

func (r *fakeRepository) seedStagingCleanup(cleanup export.UnloadStagingCleanup) {
	r.seed(export.Unload{ID: cleanup.UnloadID, Status: export.UnloadStatusFailed})
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[cleanup.UnloadID].staging = &fakeObjectRecord{
		bucket: cleanup.Bucket, key: cleanup.Key, workerID: "gone-worker", leaseToken: "gone-lease",
		createdAt: r.now.Add(-UnloadLeaseDuration),
	}
}

// seedPublicationCleanup stores a publication left to reconcile that was already
// tried priorAttempts times.
func (r *fakeRepository) seedPublicationCleanup(cleanup export.UnloadPublicationCleanup, priorAttempts int32) {
	r.seed(export.Unload{ID: cleanup.UnloadID, Status: cleanup.Status})
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[cleanup.UnloadID].publication = &fakeObjectRecord{
		bucket: cleanup.Bucket, key: cleanup.Key, token: cleanup.PublicationToken,
		workerID: "gone-worker", leaseToken: "gone-lease", createdAt: r.now, attempts: priorAttempts,
	}
}

func (r *fakeRepository) advance(delay time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.now = r.now.Add(delay)
}

// setStatus stands in for the outcome a crashed worker's transaction left behind.
func (r *fakeRepository) setStatus(id int64, status export.Status) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[id].unload.Status = status
}

// row returns a snapshot of the stored row.
func (r *fakeRepository) row(id int64) fakeUnloadRow {
	r.mu.Lock()
	defer r.mu.Unlock()
	return *r.rows[id]
}

// retryDelay reports how far in the future a retry time lies.
func (r *fakeRepository) retryDelay(retryAt time.Time) time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	return retryAt.Sub(r.now)
}

// events returns the claim and failure order for tests about work priority.
func (r *fakeRepository) events() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.journal)
}

// open starts an operation: like a database call it fails on a finished context
// and while the store is down. The caller holds the lock until it returns.
func (r *fakeRepository) open(ctx context.Context) (func(), error) {
	r.mu.Lock()
	if err := cmp.Or(ctx.Err(), r.failAll); err != nil {
		r.mu.Unlock()
		return nil, err
	}
	return r.mu.Unlock, nil
}

func (r *fakeRepository) token(prefix string) string {
	r.tokens++
	return fmt.Sprintf("%s-%d", prefix, r.tokens)
}

// ordered returns rows oldest first, the order every claim query uses.
func (r *fakeRepository) ordered() []*fakeUnloadRow {
	ids := slices.Sorted(maps.Keys(r.rows))
	rows := make([]*fakeUnloadRow, 0, len(ids))
	for _, id := range ids {
		rows = append(rows, r.rows[id])
	}
	return rows
}

func (row *fakeUnloadRow) view() export.Unload {
	unload := row.unload
	unload.LeaseToken = ""
	unload.OwnerUserID = 0
	return unload
}

func (row *fakeUnloadRow) clearLease() {
	row.workerID, row.unload.LeaseToken, row.lockedAt = "", "", time.Time{}
}

func (row *fakeUnloadRow) leaseExpired(now time.Time, lease time.Duration) bool {
	return row.lockedAt.IsZero() || !row.lockedAt.After(now.Add(-lease))
}

func (row *fakeUnloadRow) held(workerID, leaseToken string) bool {
	return row.unload.Status == export.UnloadStatusInProgress &&
		row.workerID == workerID && row.unload.LeaseToken == leaseToken
}

func (row *fakeUnloadRow) claimable(now time.Time, lease time.Duration, maxAttempts int) bool {
	due := row.unload.Status == export.UnloadStatusCreated && !row.retryAt.After(now)
	due = due || row.unload.Status == export.UnloadStatusInProgress && row.leaseExpired(now, lease)
	return due && row.attempts < maxAttempts && row.staging == nil && row.publication == nil
}

func (row *fakeUnloadRow) deadLetterable(now time.Time, lease time.Duration, maxAttempts int) bool {
	return row.unload.Status == export.UnloadStatusInProgress &&
		row.leaseExpired(now, lease) && row.attempts >= maxAttempts
}

func (row *fakeUnloadRow) deadLetter(diagnostic string) {
	row.unload.Status = export.UnloadStatusFailed
	row.lastError = diagnostic
	row.retryAt = time.Time{}
	row.clearLease()
	row.failureNotice = fakeNotification{}
}

func (r *fakeRepository) claim(row *fakeUnloadRow, workerID string) export.Unload {
	row.failureNotice.sent = true
	row.unload.Status = export.UnloadStatusInProgress
	row.attempts++
	row.lastError = ""
	row.retryAt = time.Time{}
	row.lockedAt = r.now
	row.workerID = workerID
	row.unload.LeaseToken = r.token("lease")
	claimed := row.view()
	claimed.LeaseToken = row.unload.LeaseToken
	return claimed
}

// visibleTo mirrors the access predicate shared by the unload queries.
func (row *fakeUnloadRow) visibleTo(scope export.AccessScope) bool {
	owned := row.unload.OwnerUserID == scope.UserID && scope.UserID != 0
	legacy := row.unload.OwnerUserID == 0 && row.unload.Author == scope.Login
	return owned || legacy || row.withinAdminScope(scope)
}

func (row *fakeUnloadRow) withinAdminScope(scope export.AccessScope) bool {
	if !scope.AdminOverride {
		return false
	}
	if scope.AllRegions {
		return true
	}
	regions := row.unload.Request.Regions
	return len(regions) > 0 && !slices.ContainsFunc(regions, func(requested region.Region) bool {
		return !slices.Contains(scope.RegionIDs, int32(requested))
	})
}

func (r *fakeRepository) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	done, err := r.open(ctx)
	if err != nil {
		return 0, err
	}
	defer done()
	if unload.OwnerUserID <= 0 {
		return 0, errors.New("owner user ID is required")
	}
	// The request is JSONB in the table, so only what survives encoding is stored.
	encoded, err := json.Marshal(unload.Request)
	if err != nil {
		return 0, err
	}
	var request export.GetIndicatorFilter
	if err = json.Unmarshal(encoded, &request); err != nil {
		return 0, err
	}
	unload.Request = request
	unload.ID = r.nextID
	unload.CreatedAt, unload.UpdatedAt = r.now, r.now
	r.nextID++
	r.rows[unload.ID] = &fakeUnloadRow{unload: unload}
	return unload.ID, nil
}

func (r *fakeRepository) GetUnloadList(ctx context.Context, scope export.AccessScope) ([]export.Unload, error) {
	done, err := r.open(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	unloads := []export.Unload{}
	for _, row := range r.ordered() {
		if row.withinAdminScope(scope) {
			unloads = append(unloads, row.view())
		}
	}
	slices.SortStableFunc(unloads, func(a, b export.Unload) int { return b.UpdatedAt.Compare(a.UpdatedAt) })
	return unloads, nil
}

func (r *fakeRepository) GetUnloadListByLogin(ctx context.Context, login string, scope export.AccessScope) ([]export.Unload, error) {
	done, err := r.open(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	unloads := []export.Unload{}
	for _, row := range r.ordered() {
		own := (!scope.AdminOverride || login == scope.Login) && (row.unload.OwnerUserID == scope.UserID ||
			row.unload.OwnerUserID == 0 && row.unload.Author == scope.Login)
		if own || row.unload.Author == login && row.withinAdminScope(scope) {
			unloads = append(unloads, row.view())
		}
	}
	slices.Reverse(unloads)
	return unloads, nil
}

func (r *fakeRepository) GetDownloadObject(ctx context.Context, id int64, scope export.AccessScope) (export.StorageObject, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.StorageObject{}, err
	}
	defer done()
	row, found := r.rows[id]
	if !found || !row.visibleTo(scope) || row.unload.Status != export.UnloadStatusCompleted ||
		row.unload.OutputKey == "" || row.unload.OutputExpiresAt == nil || !row.unload.OutputExpiresAt.After(r.now) {
		return export.StorageObject{}, export.ErrUnloadNotFound
	}
	return export.StorageObject{
		Bucket: row.unload.OutputBucket, Key: row.unload.OutputKey, ExpiresAt: *row.unload.OutputExpiresAt,
	}, nil
}

func (r *fakeRepository) CancelUnload(ctx context.Context, id int64, scope export.AccessScope) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	row, found := r.rows[id]
	active := found && (row.unload.Status == export.UnloadStatusCreated || row.unload.Status == export.UnloadStatusInProgress)
	if !active || !row.visibleTo(scope) {
		return export.ErrUnloadNotFound
	}
	row.unload.Status = export.UnloadStatusCanceled
	row.retryAt = time.Time{}
	row.clearLease()
	return nil
}

func (r *fakeRepository) ClaimNextUnloadRequest(
	ctx context.Context,
	workerID string,
	leaseDuration time.Duration,
	maxAttempts int,
	deadLetterBatchSize int,
	leaseExpiredDiagnostic string,
) (export.Unload, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.Unload{}, err
	}
	defer done()
	r.journal = append(r.journal, "export-claim")
	var next *fakeUnloadRow
	for _, row := range r.ordered() {
		switch {
		case row.deadLetterable(r.now, leaseDuration, maxAttempts) && deadLetterBatchSize > 0:
			row.deadLetter(leaseExpiredDiagnostic)
			deadLetterBatchSize--
		case next == nil && row.claimable(r.now, leaseDuration, maxAttempts):
			next = row
		}
	}
	if next == nil {
		return export.Unload{}, export.ErrNoPendingWork
	}
	return r.claim(next, workerID), nil
}

func (r *fakeRepository) ClaimUnloadRequestByID(
	ctx context.Context,
	id int64,
	workerID string,
	leaseDuration time.Duration,
	maxAttempts int,
	leaseExpiredDiagnostic string,
) (export.Unload, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.Unload{}, err
	}
	defer done()
	row, found := r.rows[id]
	if !found {
		return export.Unload{}, noRow("claim unload request")
	}
	if row.deadLetterable(r.now, leaseDuration, maxAttempts) {
		row.deadLetter(leaseExpiredDiagnostic)
		return export.Unload{}, noRow("claim unload request")
	}
	if !row.claimable(r.now, leaseDuration, maxAttempts) {
		return export.Unload{}, noRow("claim unload request")
	}
	return r.claim(row, workerID), nil
}

func (r *fakeRepository) RenewUnloadLease(
	ctx context.Context,
	id int64,
	workerID, leaseToken string,
	leaseDuration time.Duration,
) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	row, found := r.rows[id]
	if !found || !row.held(workerID, leaseToken) || row.leaseExpired(r.now, leaseDuration) {
		return false, nil
	}
	row.lockedAt = r.now
	return true, nil
}

func (r *fakeRepository) FailUnload(
	ctx context.Context,
	id int64,
	unloadErr error,
	workerID, leaseToken string,
	maxAttempts int,
	retryDelay time.Duration,
) (export.Status, bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.UnloadStatusUnknown, false, err
	}
	defer done()
	r.journal = append(r.journal, "export-failed")
	row, found := r.rows[id]
	if !found || !row.held(workerID, leaseToken) {
		return export.UnloadStatusUnknown, false, nil
	}
	row.lastError = unloadErr.Error()
	if row.attempts >= maxAttempts {
		row.unload.Status = export.UnloadStatusFailed
		row.retryAt = time.Time{}
	} else {
		row.unload.Status = export.UnloadStatusCreated
		row.retryAt = r.now.Add(retryDelay)
	}
	row.clearLease()
	return row.unload.Status, true, nil
}

func (r *fakeRepository) PublishUnload(
	ctx context.Context,
	id int64,
	bucket, key, workerID, leaseToken string,
	leaseDuration time.Duration,
	publish func(context.Context) error,
) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	row, found := r.rows[id]
	live := func() bool {
		return found && row.held(workerID, leaseToken) && !row.leaseExpired(r.now, leaseDuration)
	}
	if !live() {
		return false, nil
	}
	// Nothing is held during the copy, so the scenario may touch the row.
	r.mu.Unlock()
	err = publish(ctx)
	r.mu.Lock()
	if err != nil {
		return false, fmt.Errorf("publish object: %w", err)
	}
	if r.failDone != nil {
		return false, r.failDone
	}
	if !live() {
		return false, nil
	}
	expiresAt := r.now.Add(24 * time.Hour)
	row.unload.Status = export.UnloadStatusCompleted
	row.unload.OutputBucket, row.unload.OutputKey, row.unload.OutputExpiresAt = bucket, key, &expiresAt
	row.lastError = ""
	row.retryAt = time.Time{}
	row.clearLease()
	return true, nil
}

// noRow is what a fenced update reports when its predicate matched nothing.
func noRow(operation string) error {
	return fmt.Errorf("%s: %w", operation, pgx.ErrNoRows)
}

func (r *fakeRepository) RecordUnloadStagingObject(ctx context.Context, id int64, bucket, key, workerID, leaseToken string) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	row, found := r.rows[id]
	if !found || !row.held(workerID, leaseToken) || row.staging != nil {
		return noRow("record unload staging object")
	}
	row.staging = &fakeObjectRecord{bucket: bucket, key: key, workerID: workerID, leaseToken: leaseToken, createdAt: r.now}
	return nil
}

func (r *fakeRepository) ClearUnloadStagingObject(ctx context.Context, id int64, key, workerID, leaseToken string) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	row, found := r.rows[id]
	if !found || row.staging == nil || row.staging.key != key ||
		row.staging.workerID != workerID || row.staging.leaseToken != leaseToken {
		return noRow("clear unload staging object")
	}
	row.staging = nil
	return nil
}

// cleanupDue reports whether a record may be claimed for cleanup: its retry time
// has passed and nobody holds a live cleanup lease on it.
func (record *fakeObjectRecord) cleanupDue(now time.Time) bool {
	return !record.retryAt.After(now) && (record.cleanupToken == "" || !record.cleanupExpiresAt.After(now))
}

func (r *fakeRepository) claimCleanup(record *fakeObjectRecord, workerID string, lease time.Duration) {
	record.attempts++
	record.cleanupWorker = workerID
	record.cleanupToken = r.token("cleanup")
	record.cleanupExpiresAt = r.now.Add(lease)
	record.retryAt = time.Time{}
	record.lastError = ""
}

func (r *fakeRepository) failCleanup(record *fakeObjectRecord, cleanupErr error, retryDelay time.Duration) {
	record.retryAt = r.now.Add(retryDelay)
	record.cleanupWorker, record.cleanupToken, record.cleanupExpiresAt = "", "", time.Time{}
	record.lastError = cleanupErr.Error()
}

func (row *fakeUnloadRow) activelyHeldBy(record *fakeObjectRecord, now time.Time, lease time.Duration) bool {
	return row.held(record.workerID, record.leaseToken) && !row.leaseExpired(now, lease)
}

func (r *fakeRepository) ClaimNextUnloadStagingCleanup(
	ctx context.Context,
	workerID string,
	staleAfter, leaseDuration time.Duration,
) (export.UnloadStagingCleanup, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.UnloadStagingCleanup{}, err
	}
	defer done()
	for _, row := range r.ordered() {
		record := row.staging
		if record == nil || record.createdAt.After(r.now.Add(-staleAfter)) ||
			!record.cleanupDue(r.now) || row.activelyHeldBy(record, r.now, staleAfter) {
			continue
		}
		r.claimCleanup(record, workerID, leaseDuration)
		return export.UnloadStagingCleanup{
			UnloadID: row.unload.ID, Bucket: record.bucket, Key: record.key, LeaseToken: record.cleanupToken,
		}, nil
	}
	return export.UnloadStagingCleanup{}, export.ErrNoPendingWork
}

func (r *fakeRepository) stagingCleanup(id int64, workerID, token string) *fakeUnloadRow {
	row, found := r.rows[id]
	if !found || row.staging == nil || row.staging.cleanupWorker != workerID || row.staging.cleanupToken != token {
		return nil
	}
	return row
}

func (r *fakeRepository) CompleteUnloadStagingCleanup(ctx context.Context, cleanup export.UnloadStagingCleanup, workerID string) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	row := r.stagingCleanup(cleanup.UnloadID, workerID, cleanup.LeaseToken)
	if row == nil {
		return noRow("complete unload staging cleanup")
	}
	row.staging = nil
	return nil
}

func (r *fakeRepository) FailUnloadStagingCleanup(
	ctx context.Context,
	cleanup export.UnloadStagingCleanup,
	workerID string,
	cleanupErr error,
	retryDelay time.Duration,
) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	row := r.stagingCleanup(cleanup.UnloadID, workerID, cleanup.LeaseToken)
	if row == nil {
		return noRow("fail unload staging cleanup")
	}
	r.failCleanup(row.staging, cleanupErr, retryDelay)
	return nil
}

func (r *fakeRepository) RecordUnloadPublicationObject(ctx context.Context, id int64, bucket, key, publicationToken, workerID, leaseToken string) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	row, found := r.rows[id]
	if !found || !row.held(workerID, leaseToken) || row.publication != nil {
		return noRow("record unload publication object")
	}
	row.publication = &fakeObjectRecord{
		bucket: bucket, key: key, token: publicationToken, workerID: workerID, leaseToken: leaseToken, createdAt: r.now,
	}
	return nil
}

func (r *fakeRepository) ClearUnloadPublicationObject(ctx context.Context, id int64, key, publicationToken, workerID, leaseToken string) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	row, found := r.rows[id]
	if !found || row.unload.Status != export.UnloadStatusCompleted || row.publication == nil ||
		row.publication.key != key || row.publication.token != publicationToken ||
		row.publication.workerID != workerID || row.publication.leaseToken != leaseToken {
		return noRow("clear unload publication object")
	}
	row.publication = nil
	return nil
}

func (r *fakeRepository) ClaimNextUnloadPublicationCleanup(
	ctx context.Context,
	workerID string,
	activeLeaseDuration, cleanupLeaseDuration time.Duration,
) (export.UnloadPublicationCleanup, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.UnloadPublicationCleanup{}, err
	}
	defer done()
	for _, row := range r.ordered() {
		record := row.publication
		if record == nil || !record.cleanupDue(r.now) {
			continue
		}
		if row.unload.Status != export.UnloadStatusCompleted && row.activelyHeldBy(record, r.now, activeLeaseDuration) {
			continue
		}
		r.claimCleanup(record, workerID, cleanupLeaseDuration)
		return export.UnloadPublicationCleanup{
			UnloadID: row.unload.ID, Status: row.unload.Status, Bucket: record.bucket, Key: record.key,
			PublicationToken: record.token, LeaseToken: record.cleanupToken, Attempts: record.attempts,
		}, nil
	}
	return export.UnloadPublicationCleanup{}, export.ErrNoPendingWork
}

func (r *fakeRepository) publicationCleanup(id int64, workerID, token string) *fakeUnloadRow {
	row, found := r.rows[id]
	if !found || row.publication == nil || row.publication.cleanupWorker != workerID || row.publication.cleanupToken != token {
		return nil
	}
	return row
}

func (r *fakeRepository) CompleteUnloadPublicationCleanup(ctx context.Context, cleanup export.UnloadPublicationCleanup, workerID string) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	row := r.publicationCleanup(cleanup.UnloadID, workerID, cleanup.LeaseToken)
	if row == nil {
		return noRow("complete unload publication cleanup")
	}
	row.publication = nil
	return nil
}

func (r *fakeRepository) FailUnloadPublicationCleanup(
	ctx context.Context,
	cleanup export.UnloadPublicationCleanup,
	workerID string,
	cleanupErr error,
	retryDelay time.Duration,
) (export.UnloadPublicationFailure, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.UnloadPublicationFailure{}, err
	}
	defer done()
	row := r.publicationCleanup(cleanup.UnloadID, workerID, cleanup.LeaseToken)
	if row == nil {
		return export.UnloadPublicationFailure{}, noRow("fail unload publication cleanup")
	}
	r.failCleanup(row.publication, cleanupErr, retryDelay)
	return export.UnloadPublicationFailure{Attempts: row.publication.attempts, NextRetryAt: row.publication.retryAt}, nil
}

func (r *fakeRepository) ClaimNextUnloadCreationNotification(
	ctx context.Context,
	workerID string,
	leaseDuration time.Duration,
) (export.UnloadCreationNotification, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.UnloadCreationNotification{}, err
	}
	defer done()
	r.journal = append(r.journal, "notification-claim")
	for _, row := range r.ordered() {
		notification := &row.notification
		if notification.sent || notification.retryAt.After(r.now) ||
			notification.leaseToken != "" && notification.expiresAt.After(r.now) {
			continue
		}
		notification.attempts++
		notification.retryAt = time.Time{}
		notification.leaseToken = r.token("notification")
		notification.expiresAt = r.now.Add(leaseDuration)
		notification.workerID = workerID
		notification.lastError = ""
		return export.UnloadCreationNotification{Unload: row.view(), LeaseToken: notification.leaseToken}, nil
	}
	return export.UnloadCreationNotification{}, export.ErrNoPendingWork
}

func (r *fakeRepository) heldNotification(id int64, workerID, leaseToken string) *fakeNotification {
	row, found := r.rows[id]
	if !found || row.notification.sent || row.notification.workerID != workerID || row.notification.leaseToken != leaseToken {
		return nil
	}
	return &row.notification
}

func (notification *fakeNotification) clearLease() {
	notification.workerID, notification.leaseToken, notification.expiresAt = "", "", time.Time{}
}

func (r *fakeRepository) CompleteUnloadCreationNotification(ctx context.Context, id int64, workerID, leaseToken string) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	notification := r.heldNotification(id, workerID, leaseToken)
	if notification == nil {
		return false, nil
	}
	notification.sent = true
	notification.retryAt = time.Time{}
	notification.lastError = ""
	notification.clearLease()
	return true, nil
}

func (r *fakeRepository) FailUnloadCreationNotification(
	ctx context.Context,
	id int64,
	notificationErr error,
	workerID, leaseToken string,
	retryDelay time.Duration,
) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	notification := r.heldNotification(id, workerID, leaseToken)
	if notification == nil {
		return false, nil
	}
	notification.retryAt = r.now.Add(retryDelay)
	notification.lastError = notificationErr.Error()
	notification.clearLease()
	return true, nil
}

func (r *fakeRepository) ClaimNextUnloadFailureNotification(
	ctx context.Context,
	workerID string,
	leaseDuration time.Duration,
	maxAttempts int,
) (export.UnloadCreationNotification, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.UnloadCreationNotification{}, err
	}
	defer done()
	for _, row := range r.ordered() {
		notice := &row.failureNotice
		if notice.sent || row.unload.Status != export.UnloadStatusFailed || notice.attempts >= maxAttempts ||
			notice.retryAt.After(r.now) || notice.leaseToken != "" && notice.expiresAt.After(r.now) {
			continue
		}
		notice.attempts++
		notice.retryAt = time.Time{}
		notice.leaseToken = r.token("failure-notice")
		notice.expiresAt = r.now.Add(leaseDuration)
		notice.workerID = workerID
		notice.lastError = ""
		return export.UnloadCreationNotification{Unload: row.view(), LeaseToken: notice.leaseToken}, nil
	}
	return export.UnloadCreationNotification{}, export.ErrNoPendingWork
}

func (r *fakeRepository) heldFailureNotice(id int64, workerID, leaseToken string) *fakeNotification {
	row, found := r.rows[id]
	if !found || row.failureNotice.sent || row.failureNotice.workerID != workerID || row.failureNotice.leaseToken != leaseToken {
		return nil
	}
	return &row.failureNotice
}

func (r *fakeRepository) CompleteUnloadFailureNotification(ctx context.Context, id int64, workerID, leaseToken string) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	notice := r.heldFailureNotice(id, workerID, leaseToken)
	if notice == nil {
		return false, nil
	}
	*notice = fakeNotification{sent: true}
	return true, nil
}

func (r *fakeRepository) FailUnloadFailureNotification(
	ctx context.Context,
	id int64,
	notificationErr error,
	workerID, leaseToken string,
	retryDelay time.Duration,
) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	notice := r.heldFailureNotice(id, workerID, leaseToken)
	if notice == nil {
		return false, nil
	}
	notice.retryAt = r.now.Add(retryDelay)
	notice.lastError = notificationErr.Error()
	notice.clearLease()
	return true, nil
}

// renewalStub is the one Repository method the lease-loop tests exercise. They
// are about goroutine ordering around a renewal, so the test owns its timing.
type renewalStub struct {
	Repository
	renew func(ctx context.Context) (bool, error)
}

func (r renewalStub) RenewUnloadLease(ctx context.Context, _ int64, _, _ string, _ time.Duration) (bool, error) {
	return r.renew(ctx)
}
