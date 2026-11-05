package exports

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type createUnloadRowStub struct {
	scan func(dest ...any) error
}

func (r createUnloadRowStub) Scan(dest ...any) error {
	return r.scan(dest...)
}

type createUnloadPoolStub struct {
	tx *createUnloadTxStub
}

func (p *createUnloadPoolStub) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row {
	return createUnloadRowStub{
		scan: func(_ ...any) error { return errors.New("unexpected call to QueryRow") },
	}
}

func (p *createUnloadPoolStub) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected call to Query")
}

func (p *createUnloadPoolStub) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("unexpected call to Exec")
}

func (p *createUnloadPoolStub) Select(context.Context, any, string, ...any) error {
	return errors.New("unexpected call to Select")
}

func (p *createUnloadPoolStub) Begin(context.Context) (pgx.Tx, error) {
	return p.tx, nil
}

func (p *createUnloadPoolStub) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return nil, errors.New("unexpected call to BeginTx")
}

func (p *createUnloadPoolStub) Close() {}

func (p *createUnloadPoolStub) Ping(context.Context) error {
	return errors.New("unexpected call to Ping")
}

func (p *createUnloadPoolStub) Acquire(context.Context) (*pgxpool.Conn, error) {
	return nil, errors.New("unexpected call to Acquire")
}

func (p *createUnloadPoolStub) AcquireFunc(context.Context, func(*pgxpool.Conn) error) error {
	return errors.New("unexpected call to AcquireFunc")
}

func (p *createUnloadPoolStub) AcquireAllIdle(context.Context) []*pgxpool.Conn {
	return nil
}

func (p *createUnloadPoolStub) Reset() {}

func (p *createUnloadPoolStub) Config() *pgxpool.Config {
	return nil
}

func (p *createUnloadPoolStub) Stat() *pgxpool.Stat {
	return nil
}

type createUnloadTxStub struct {
	query     string
	args      []any
	returnID  int64
	returnErr error
	committed bool
}

func (tx *createUnloadTxStub) Begin(context.Context) (pgx.Tx, error) {
	return nil, errors.New("unexpected call to Begin")
}
func (tx *createUnloadTxStub) Commit(context.Context) error {
	tx.committed = true
	return nil
}
func (tx *createUnloadTxStub) Rollback(context.Context) error { return nil }

func (tx *createUnloadTxStub) CopyFrom(
	context.Context,
	pgx.Identifier,
	[]string,
	pgx.CopyFromSource,
) (int64, error) {
	return 0, errors.New("unexpected call to CopyFrom")
}
func (tx *createUnloadTxStub) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults {
	return nil
}
func (tx *createUnloadTxStub) LargeObjects() pgx.LargeObjects { return pgx.LargeObjects{} }

func (tx *createUnloadTxStub) Prepare(
	context.Context,
	string,
	string,
) (*pgconn.StatementDescription, error) {
	return nil, errors.New("unexpected call to Prepare")
}

func (tx *createUnloadTxStub) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("unexpected call to Exec")
}
func (tx *createUnloadTxStub) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected call to Query")
}
func (tx *createUnloadTxStub) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	tx.query = query
	tx.args = args

	return createUnloadRowStub{
		scan: func(dest ...any) error {
			if tx.returnErr != nil {
				return tx.returnErr
			}

			id, ok := dest[0].(*int64)
			if !ok {
				return errors.New("unexpected scan destination")
			}

			*id = tx.returnID
			return nil
		},
	}
}
func (tx *createUnloadTxStub) Conn() *pgx.Conn { return nil }

func (tx *createUnloadTxStub) String() string {
	return fmt.Sprintf("query=%s", tx.query)
}

func TestRepository_CreateUnloadUsesJSONBParameter(t *testing.T) {
	t.Parallel()

	tx := &createUnloadTxStub{returnID: 42}
	pool := &createUnloadPoolStub{tx: tx}
	repo := NewStore(
		pool,
		db.New(pool),
		func(tx pgx.Tx) Queries { return db.New(tx) },
	)

	var scheduledIn pgx.Tx
	var scheduledID int64
	id, err := repo.CreateUnload(t.Context(), export.Unload{
		OwnerUserID: 7,
		Status:      export.UnloadStatusCreated,
		URL:         "https://example.com/report.xlsx",
		Author:      "tester",
		Indicator:   export.IndicatorContractFragmentation,
		Request: export.GetIndicatorFilter{
			Limit:  100,
			Offset: 20,
		},
	}, func(_ context.Context, tx pgx.Tx, unloadID int64) error {
		scheduledIn, scheduledID = tx, unloadID
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, int64(42), id)
	assert.True(t, tx.committed)
	assert.Contains(t, strings.ToLower(tx.query), "$1::text::jsonb")
	require.Len(t, tx.args, 6)
	assert.IsType(t, "", tx.args[0])
	requestJSON, ok := tx.args[0].(string)
	require.True(t, ok)
	assert.JSONEq(
		t,
		`{"page":0,"limit":100,"offset":20,"sortCriteria":null,"isFetchAll":false,"searchText":{"customer":"","customerBin":"","supplier":"","supplierBin":"","id":"","contractId":"","tenderId":""},"regions":null}`,
		requestJSON,
	)
	assert.Same(t, tx, scheduledIn, "the work is scheduled in the transaction that records the request")
	assert.Equal(t, int64(42), scheduledID)
}

func TestRepository_CreateUnloadRollsBackWhenSchedulingFails(t *testing.T) {
	t.Parallel()

	tx := &createUnloadTxStub{returnID: 42}
	pool := &createUnloadPoolStub{tx: tx}
	repo := NewStore(pool, db.New(pool), func(tx pgx.Tx) Queries { return db.New(tx) })
	expected := errors.New("queue is down")

	_, err := repo.CreateUnload(t.Context(), export.Unload{OwnerUserID: 7, Status: export.UnloadStatusCreated},
		func(context.Context, pgx.Tx, int64) error { return expected })

	require.ErrorIs(t, err, expected)
	assert.False(t, tx.committed)
}
