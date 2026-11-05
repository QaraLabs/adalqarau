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
// queries/unload_excel.sql, so a stale attempt is refused here as it is in
// production. TestRepositoryContract runs the same scenarios against this fake
// and Store on PostgreSQL to keep the two from drifting apart.
//
// Time only moves through advance, so retry rules are deterministic. Work is
// scheduled with a nil transaction; a scheduling error rolls the change back.
type fakeRepository struct {
	mu       sync.Mutex
	now      time.Time
	rows     map[int64]*fakeUnloadRow
	nextID   int64
	tokens   int
	failAll  error
	failDone error // PublishUnload fails like this after the object was published.
}

type fakeUnloadRow struct {
	unload      export.Unload
	lockedAt    time.Time
	lastError   string
	staging     *fakeObjectRecord
	publication *fakeObjectRecord
	// createdNoticeSent and failureNoticeDue are the two notices a row may owe.
	createdNoticeSent bool
	failureNoticeDue  bool
}

// fakeObjectRecord is the durable record of an object an attempt wrote.
type fakeObjectRecord struct {
	bucket, key, token string
	leaseToken         string
	createdAt          time.Time
	attempts           int32
	retryAt            time.Time
	lastError          string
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
		r.rows[unload.ID] = &fakeUnloadRow{unload: unload, createdNoticeSent: true}
		r.nextID = max(r.nextID, unload.ID+1)
	}
}

func (r *fakeRepository) seedPendingNotification(unloads ...export.Unload) {
	r.seed(unloads...)
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, unload := range unloads {
		r.rows[unload.ID].createdNoticeSent = false
	}
}

// seedClaimed stores a row an attempt already holds and returns what it holds.
func (r *fakeRepository) seedClaimed(unload export.Unload) export.Unload {
	r.seed(unload)
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.claim(r.rows[unload.ID]).Unload
}

// seedStagingCleanup stores a failed row whose attempt left its staging object.
func (r *fakeRepository) seedStagingCleanup(cleanup export.UnloadStagingCleanup) {
	r.seed(export.Unload{ID: cleanup.UnloadID, Status: export.UnloadStatusFailed})
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[cleanup.UnloadID].staging = &fakeObjectRecord{
		bucket: cleanup.Bucket, key: cleanup.Key, leaseToken: "gone-lease", createdAt: r.now,
	}
}

// seedPublicationCleanup stores a publication left to reconcile whose earlier
// reconciliation failed priorAttempts times.
func (r *fakeRepository) seedPublicationCleanup(cleanup export.UnloadPublicationCleanup, priorAttempts int32) {
	r.seed(export.Unload{ID: cleanup.UnloadID, Status: cleanup.Status})
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[cleanup.UnloadID].publication = &fakeObjectRecord{
		bucket: cleanup.Bucket, key: cleanup.Key, token: cleanup.PublicationToken,
		leaseToken: "gone-lease", createdAt: r.now, attempts: priorAttempts,
	}
}

func (r *fakeRepository) advance(delay time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.now = r.now.Add(delay)
}

// setStatus stands in for the outcome a crashed attempt's transaction left behind.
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

// ordered returns rows by ID, the order rows are created in.
func (r *fakeRepository) ordered() []*fakeUnloadRow {
	ids := slices.Sorted(maps.Keys(r.rows))
	rows := make([]*fakeUnloadRow, 0, len(ids))
	for _, id := range ids {
		rows = append(rows, r.rows[id])
	}
	return rows
}

// snapshot copies every row, so that a transaction can be rolled back.
func (r *fakeRepository) snapshot() map[int64]fakeUnloadRow {
	rows := make(map[int64]fakeUnloadRow, len(r.rows))
	for id, row := range r.rows {
		rows[id] = *row
	}
	return rows
}

func (r *fakeRepository) restore(rows map[int64]fakeUnloadRow) {
	r.rows = make(map[int64]*fakeUnloadRow, len(rows))
	for id, row := range rows {
		r.rows[id] = &row
	}
}

func (row *fakeUnloadRow) view() export.Unload {
	unload := row.unload
	unload.LeaseToken = ""
	unload.OwnerUserID = 0
	return unload
}

func (row *fakeUnloadRow) clearLease() {
	row.unload.LeaseToken, row.lockedAt = "", time.Time{}
}

func (row *fakeUnloadRow) held(leaseToken string) bool {
	return row.unload.Status == export.UnloadStatusInProgress && row.unload.LeaseToken == leaseToken
}

// leftover reports whether the attempt that recorded an object no longer holds
// the row.
func (row *fakeUnloadRow) leftover(record *fakeObjectRecord, now time.Time) bool {
	return record != nil && !record.retryAt.After(now) && !row.held(record.leaseToken)
}

func (r *fakeRepository) claim(row *fakeUnloadRow) UnloadAttempt {
	row.unload.Status = export.UnloadStatusInProgress
	row.lastError = ""
	row.lockedAt = r.now
	row.unload.LeaseToken = r.token("lease")
	claimed := row.view()
	claimed.LeaseToken = row.unload.LeaseToken
	attempt := UnloadAttempt{Unload: claimed}
	if record := row.staging; record != nil {
		attempt.LeftoverStaging = &export.UnloadStagingCleanup{
			UnloadID: row.unload.ID, Bucket: record.bucket, Key: record.key, LeaseToken: record.leaseToken,
		}
	}
	if record := row.publication; record != nil {
		attempt.LeftoverPublication = row.publicationCleanup(record)
	}
	return attempt
}

func (row *fakeUnloadRow) publicationCleanup(record *fakeObjectRecord) *export.UnloadPublicationCleanup {
	return &export.UnloadPublicationCleanup{
		UnloadID: row.unload.ID, Status: row.unload.Status, Bucket: record.bucket, Key: record.key,
		PublicationToken: record.token, Attempts: record.attempts,
	}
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

func (r *fakeRepository) CreateUnload(ctx context.Context, unload export.Unload, schedule Scheduler) (int64, error) {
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
	if err = schedule(ctx, nil, unload.ID); err != nil {
		return 0, fmt.Errorf("schedule unload request: %w", err)
	}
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
	row.clearLease()
	return nil
}

func (r *fakeRepository) ClaimUnload(ctx context.Context, id int64) (UnloadAttempt, error) {
	done, err := r.open(ctx)
	if err != nil {
		return UnloadAttempt{}, err
	}
	defer done()
	row, found := r.rows[id]
	if !found || row.unload.Status != export.UnloadStatusCreated && row.unload.Status != export.UnloadStatusInProgress {
		return UnloadAttempt{}, fmt.Errorf("claim unload request: %w", export.ErrNoPendingWork)
	}
	return r.claim(row), nil
}

func (r *fakeRepository) FailUnload(
	ctx context.Context,
	id int64,
	leaseToken string,
	unloadErr error,
	final bool,
	notify Scheduler,
) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	row, found := r.rows[id]
	if !found || !row.held(leaseToken) {
		return false, nil
	}
	before := *row
	row.lastError = unloadErr.Error()
	row.unload.Status = export.UnloadStatusCreated
	if final {
		row.unload.Status = export.UnloadStatusFailed
		row.failureNoticeDue = true
	}
	row.clearLease()
	if final {
		if err = notify(ctx, nil, id); err != nil {
			*row = before
			return false, fmt.Errorf("schedule unload failure notification: %w", err)
		}
	}
	return true, nil
}

func (r *fakeRepository) FailAbandonedUnloads(
	ctx context.Context,
	abandonedAfter time.Duration,
	diagnostic string,
	notify Scheduler,
) ([]int64, error) {
	done, err := r.open(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	before := r.snapshot()
	var ids []int64
	for _, row := range r.ordered() {
		if row.unload.Status != export.UnloadStatusInProgress || row.lockedAt.After(r.now.Add(-abandonedAfter)) {
			continue
		}
		row.unload.Status = export.UnloadStatusFailed
		row.lastError = diagnostic
		row.failureNoticeDue = true
		row.clearLease()
		if err = notify(ctx, nil, row.unload.ID); err != nil {
			r.restore(before)
			return nil, fmt.Errorf("schedule unload failure notification: %w", err)
		}
		ids = append(ids, row.unload.ID)
	}
	return ids, nil
}

func (r *fakeRepository) PublishUnload(
	ctx context.Context,
	id int64,
	bucket, key, leaseToken string,
	publish func(context.Context) error,
) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	row, found := r.rows[id]
	if !found || !row.held(leaseToken) {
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
	if !row.held(leaseToken) {
		return false, nil
	}
	expiresAt := r.now.Add(24 * time.Hour)
	row.unload.Status = export.UnloadStatusCompleted
	row.unload.OutputBucket, row.unload.OutputKey, row.unload.OutputExpiresAt = bucket, key, &expiresAt
	row.lastError = ""
	row.clearLease()
	return true, nil
}

// noRow is what a fenced update reports when its predicate matched nothing.
func (r *fakeRepository) RecordUnloadStagingObject(ctx context.Context, id int64, bucket, key, leaseToken string) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	row, found := r.rows[id]
	if !found || !row.held(leaseToken) || row.staging != nil {
		return fmt.Errorf("record unload staging object: %w", errUnloadLeaseLost)
	}
	row.staging = &fakeObjectRecord{bucket: bucket, key: key, leaseToken: leaseToken, createdAt: r.now}
	return nil
}

func (r *fakeRepository) stagingRecord(cleanup export.UnloadStagingCleanup) *fakeUnloadRow {
	row, found := r.rows[cleanup.UnloadID]
	if !found || row.staging == nil || row.staging.key != cleanup.Key || row.staging.leaseToken != cleanup.LeaseToken {
		return nil
	}
	return row
}

func (r *fakeRepository) ClearUnloadStagingObject(ctx context.Context, cleanup export.UnloadStagingCleanup) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	row := r.stagingRecord(cleanup)
	if row == nil {
		return false, nil
	}
	row.staging = nil
	return true, nil
}

// byCreation orders rows by when their object was recorded, as the cleanup
// queries do.
func byCreation(record func(*fakeUnloadRow) *fakeObjectRecord) func(a, b *fakeUnloadRow) int {
	return func(a, b *fakeUnloadRow) int {
		return cmp.Or(record(a).createdAt.Compare(record(b).createdAt), cmp.Compare(a.unload.ID, b.unload.ID))
	}
}

func (r *fakeRepository) NextUnloadStagingCleanup(ctx context.Context) (export.UnloadStagingCleanup, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.UnloadStagingCleanup{}, err
	}
	defer done()
	var due []*fakeUnloadRow
	for _, row := range r.ordered() {
		if row.leftover(row.staging, r.now) {
			due = append(due, row)
		}
	}
	if len(due) == 0 {
		return export.UnloadStagingCleanup{}, export.ErrNoPendingWork
	}
	row := slices.MinFunc(due, byCreation(func(row *fakeUnloadRow) *fakeObjectRecord { return row.staging }))
	return export.UnloadStagingCleanup{
		UnloadID: row.unload.ID, Bucket: row.staging.bucket, Key: row.staging.key, LeaseToken: row.staging.leaseToken,
	}, nil
}

func (r *fakeRepository) failCleanup(record *fakeObjectRecord, cleanupErr error, retryDelay time.Duration) {
	record.attempts++
	record.retryAt = r.now.Add(retryDelay)
	record.lastError = cleanupErr.Error()
}

func (r *fakeRepository) FailUnloadStagingCleanup(
	ctx context.Context,
	cleanup export.UnloadStagingCleanup,
	cleanupErr error,
	retryDelay time.Duration,
) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	if row := r.stagingRecord(cleanup); row != nil {
		r.failCleanup(row.staging, cleanupErr, retryDelay)
	}
	return nil
}

func (r *fakeRepository) RecordUnloadPublicationObject(
	ctx context.Context,
	id int64,
	bucket, key, publicationToken, leaseToken string,
) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	row, found := r.rows[id]
	if !found || !row.held(leaseToken) || row.publication != nil {
		return fmt.Errorf("record unload publication object: %w", errUnloadLeaseLost)
	}
	row.publication = &fakeObjectRecord{
		bucket: bucket, key: key, token: publicationToken, leaseToken: leaseToken, createdAt: r.now,
	}
	return nil
}

func (r *fakeRepository) publicationRecord(cleanup export.UnloadPublicationCleanup) *fakeUnloadRow {
	row, found := r.rows[cleanup.UnloadID]
	if !found || row.publication == nil || row.publication.key != cleanup.Key ||
		row.publication.token != cleanup.PublicationToken {
		return nil
	}
	return row
}

func (r *fakeRepository) ClearUnloadPublicationObject(ctx context.Context, cleanup export.UnloadPublicationCleanup) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	row := r.publicationRecord(cleanup)
	if row == nil || row.unload.Status != export.UnloadStatusCompleted {
		return false, nil
	}
	row.publication = nil
	return true, nil
}

func (r *fakeRepository) CompleteUnloadPublicationCleanup(ctx context.Context, cleanup export.UnloadPublicationCleanup) (bool, error) {
	done, err := r.open(ctx)
	if err != nil {
		return false, err
	}
	defer done()
	row := r.publicationRecord(cleanup)
	if row == nil {
		return false, nil
	}
	row.publication = nil
	return true, nil
}

func (r *fakeRepository) NextUnloadPublicationCleanup(ctx context.Context) (export.UnloadPublicationCleanup, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.UnloadPublicationCleanup{}, err
	}
	defer done()
	var due []*fakeUnloadRow
	for _, row := range r.ordered() {
		if row.leftover(row.publication, r.now) {
			due = append(due, row)
		}
	}
	if len(due) == 0 {
		return export.UnloadPublicationCleanup{}, export.ErrNoPendingWork
	}
	row := slices.MinFunc(due, byCreation(func(row *fakeUnloadRow) *fakeObjectRecord { return row.publication }))
	return *row.publicationCleanup(row.publication), nil
}

func (r *fakeRepository) FailUnloadPublicationCleanup(
	ctx context.Context,
	cleanup export.UnloadPublicationCleanup,
	cleanupErr error,
	retryDelay time.Duration,
) (export.UnloadPublicationFailure, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.UnloadPublicationFailure{}, err
	}
	defer done()
	row := r.publicationRecord(cleanup)
	if row == nil {
		return export.UnloadPublicationFailure{Attempts: cleanup.Attempts + 1, NextRetryAt: r.now.Add(retryDelay)}, nil
	}
	r.failCleanup(row.publication, cleanupErr, retryDelay)
	return export.UnloadPublicationFailure{Attempts: row.publication.attempts, NextRetryAt: row.publication.retryAt}, nil
}

func (r *fakeRepository) GetUnloadCreationNotification(ctx context.Context, id int64) (export.Unload, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.Unload{}, err
	}
	defer done()
	row, found := r.rows[id]
	if !found || row.createdNoticeSent {
		return export.Unload{}, export.ErrNoPendingWork
	}
	return row.view(), nil
}

func (r *fakeRepository) CompleteUnloadCreationNotification(ctx context.Context, id int64) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	if row, found := r.rows[id]; found {
		row.createdNoticeSent = true
	}
	return nil
}

func (r *fakeRepository) GetUnloadFailureNotification(ctx context.Context, id int64) (export.Unload, error) {
	done, err := r.open(ctx)
	if err != nil {
		return export.Unload{}, err
	}
	defer done()
	row, found := r.rows[id]
	if !found || row.unload.Status != export.UnloadStatusFailed || !row.failureNoticeDue {
		return export.Unload{}, export.ErrNoPendingWork
	}
	return row.view(), nil
}

func (r *fakeRepository) CompleteUnloadFailureNotification(ctx context.Context, id int64) error {
	done, err := r.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	if row, found := r.rows[id]; found {
		row.failureNoticeDue = false
	}
	return nil
}

// fakeQueue records the work a use case scheduled. A scheduling error fails
// the transaction it belongs to.
type fakeQueue struct {
	mu             sync.Mutex
	unloads        []int64
	failureNotices []int64
	err            error
}

func (q *fakeQueue) EnqueueUnloadTx(_ context.Context, _ pgx.Tx, unloadID int64) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.err != nil {
		return q.err
	}
	q.unloads = append(q.unloads, unloadID)
	return nil
}

func (q *fakeQueue) EnqueueFailureNotificationTx(_ context.Context, _ pgx.Tx, unloadID int64) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.err != nil {
		return q.err
	}
	q.failureNotices = append(q.failureNotices, unloadID)
	return nil
}

func (q *fakeQueue) scheduled() (unloads, failureNotices []int64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return slices.Clone(q.unloads), slices.Clone(q.failureNotices)
}
