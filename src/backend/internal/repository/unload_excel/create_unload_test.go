package repository

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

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
	query     string
	args      []any
	returnID  int64
	returnErr error
}

func (p *createUnloadPoolStub) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	p.query = query
	p.args = args

	return createUnloadRowStub{
		scan: func(dest ...any) error {
			if p.returnErr != nil {
				return p.returnErr
			}

			id, ok := dest[0].(*int64)
			if !ok {
				return errors.New("unexpected scan destination")
			}

			*id = p.returnID
			return nil
		},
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
	return nil, errors.New("unexpected call to Begin")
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

func TestRepository_CreateUnloadUsesJSONBParameter(t *testing.T) {
	t.Parallel()

	pool := &createUnloadPoolStub{returnID: 42}
	repo := NewUnloadExcelRepository(pool)

	id, err := repo.CreateUnload(t.Context(), export.Unload{
		Priority:  5,
		Status:    export.UnloadStatusCreated,
		URL:       "https://example.com/report.xlsx",
		Author:    "tester",
		Indicator: export.IndicatorContractFragmentation,
		Request: export.GetIndicatorFilter{
			Limit:  100,
			Offset: 20,
		},
	})

	require.NoError(t, err)
	assert.Equal(t, int64(42), id)
	assert.Contains(t, strings.ToLower(pool.query), "$2::jsonb")
	require.Len(t, pool.args, 6)
	assert.IsType(t, json.RawMessage{}, pool.args[1])
	assert.JSONEq(t, `{"page":0,"limit":100,"offset":20,"sortCriteria":null,"isFetchAll":false,"searchText":{"customer":"","supplier":"","id":""},"regions":null,"year":0,"faktTradeMethod":"","hidden":false,"status":0}`, string(pool.args[1].(json.RawMessage)))
}
