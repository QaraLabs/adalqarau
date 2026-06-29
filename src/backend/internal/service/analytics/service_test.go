package analytics

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_RefreshAll_AllAggregatesWithinOneTransaction(t *testing.T) {
	t.Parallel()

	tx := &mockTx{
		execFunc: func(_ context.Context, sql string, _ ...interface{}) (pgconn.CommandTag, error) {
			return pgconn.CommandTag{}, nil
		},
		commitFunc: func(_ context.Context) error {
			return nil
		},
	}
	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			return tx, nil
		},
	}
	svc := NewService(newBaseQueries(t), pool)

	err := svc.RefreshAll(
		t.Context(),
		serviceconfig.DefaultBusinessConfig(),
	)
	require.NoError(t, err)

	require.Len(t, tx.execStatements, 19)
	assert.Len(t, pool.begun, 1)
	assert.True(t, tx.commitCalled)
	assert.False(t, tx.rollbackCalled)

	for _, table := range []string{
		"analytics_market_stats",
		"analytics_regional_trends",
		"analytics_tender_competition",
		"analytics_participant_distribution",
		"analytics_indicators_by_year",
		"analytics_indicators_by_region",
		"analytics_partnership_by_trade_method",
		"analytics_company_indicator_counts",
		"analytics_company_indicator_yearly_counts",
	} {
		assert.Equal(t, 1, countSQL(tx.execStatements, "DELETE FROM "+table))
		assert.Equal(t, 0, countSQL(tx.execStatements, "TRUNCATE TABLE "+table))
		assert.Equal(t, 1, countSQL(tx.execStatements, "INSERT INTO "+table))
	}
	assert.Equal(t, 1, countSQL(tx.execStatements, "DELETE FROM indicator_response_cache"))
}

func TestService_RefreshAll_Rollbacks_OnRefresherError(t *testing.T) {
	t.Parallel()

	tx := &mockTx{
		execFunc: func(_ context.Context, sql string, _ ...interface{}) (pgconn.CommandTag, error) {
			if strings.Contains(sql, "INSERT INTO analytics_market_stats") {
				return pgconn.CommandTag{}, errors.New("analytics refresh failure")
			}
			return pgconn.CommandTag{}, nil
		},
	}
	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			return tx, nil
		},
	}
	svc := NewService(newBaseQueries(t), pool)

	err := svc.RefreshAll(
		t.Context(),
		serviceconfig.DefaultBusinessConfig(),
	)
	require.Error(t, err)

	assert.Len(t, pool.begun, 1)
	assert.False(t, tx.commitCalled)
	assert.True(t, tx.rollbackCalled)
	assert.Equal(t, 1, countSQL(tx.execStatements, "DELETE FROM analytics_market_stats"))
	assert.Equal(t, 1, countSQL(tx.execStatements, "INSERT INTO analytics_market_stats"))
	assert.Equal(t, 0, countSQL(tx.execStatements, "TRUNCATE TABLE analytics_market_stats"))
}

func newBaseQueries(t *testing.T) *db.Queries {
	t.Helper()

	return db.New(&baseQueryDB{
		execFunc: func(_ context.Context, _ string, _ ...interface{}) (pgconn.CommandTag, error) {
			t.Fatal("base DB should not be used when transaction source is present")
			return pgconn.CommandTag{}, nil
		},
	})
}

func countSQL(statements []string, needle string) int {
	count := 0
	for _, statement := range statements {
		if strings.Contains(statement, needle) {
			count++
		}
	}
	return count
}

type mockPool struct {
	begun     []context.Context
	beginFunc func(context.Context) (pgx.Tx, error)
}

func (m *mockPool) Begin(ctx context.Context) (pgx.Tx, error) {
	if m.beginFunc != nil {
		m.begun = append(m.begun, ctx)
		return m.beginFunc(ctx)
	}
	return nil, nil
}

type mockTx struct {
	execFunc     func(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
	commitFunc   func(context.Context) error
	rollbackFunc func(context.Context) error

	execStatements []string
	commitCalled   bool
	rollbackCalled bool
}

func (m *mockTx) Begin(_ context.Context) (pgx.Tx, error) {
	return nil, errors.New("not implemented")
}

func (m *mockTx) Commit(ctx context.Context) error {
	m.commitCalled = true
	if m.commitFunc != nil {
		return m.commitFunc(ctx)
	}
	return nil
}

func (m *mockTx) Rollback(ctx context.Context) error {
	m.rollbackCalled = true
	if m.rollbackFunc != nil {
		return m.rollbackFunc(ctx)
	}
	return nil
}

func (m *mockTx) Exec(
	ctx context.Context,
	sql string,
	args ...interface{},
) (pgconn.CommandTag, error) {
	m.execStatements = append(m.execStatements, sql)
	if m.execFunc != nil {
		return m.execFunc(ctx, sql, args...)
	}
	return pgconn.CommandTag{}, nil
}

func (m *mockTx) Query(_ context.Context, _ string, _ ...interface{}) (pgx.Rows, error) {
	return nil, errors.New("not implemented")
}

func (m *mockTx) QueryRow(_ context.Context, _ string, _ ...interface{}) pgx.Row {
	return nil
}

func (m *mockTx) CopyFrom(
	_ context.Context,
	_ pgx.Identifier,
	_ []string,
	_ pgx.CopyFromSource,
) (int64, error) {
	return 0, errors.New("not implemented")
}

func (m *mockTx) SendBatch(_ context.Context, _ *pgx.Batch) pgx.BatchResults {
	return nil
}

func (m *mockTx) LargeObjects() pgx.LargeObjects {
	return pgx.LargeObjects{}
}

func (m *mockTx) Prepare(_ context.Context, _, _ string) (*pgconn.StatementDescription, error) {
	return nil, errors.New("not implemented")
}

func (m *mockTx) Conn() *pgx.Conn {
	return nil
}

type baseQueryDB struct {
	execFunc func(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
}

func (m *baseQueryDB) Exec(
	ctx context.Context,
	sql string,
	args ...interface{},
) (pgconn.CommandTag, error) {
	return m.execFunc(ctx, sql, args...)
}

func (m *baseQueryDB) Query(_ context.Context, _ string, _ ...interface{}) (pgx.Rows, error) {
	return nil, nil
}

func (m *baseQueryDB) QueryRow(_ context.Context, _ string, _ ...interface{}) pgx.Row {
	return nil
}
