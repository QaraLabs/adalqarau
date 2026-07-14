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

func TestService_RefreshAll_UsesOneConfiguredTransactionPerAggregate(t *testing.T) {
	t.Parallel()

	var transactions []*mockTx
	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			tx := &mockTx{}
			transactions = append(transactions, tx)
			return tx, nil
		},
	}
	baseDB := &baseQueryDB{}
	svc := NewService(db.New(baseDB), pool, func(tx pgx.Tx) Queries {
		return db.New(tx)
	})

	err := svc.RefreshAll(t.Context(), serviceconfig.DefaultBusinessConfig())
	require.NoError(t, err)

	require.Len(t, transactions, 9)
	assert.Len(t, pool.begun, 9)
	var statements []string
	for _, tx := range transactions {
		require.Len(t, tx.execCalls, 5)
		assert.Contains(t, tx.execCalls[0].sql, "set_config('statement_timeout'")
		assert.Equal(t, []interface{}{analyticsStatementTimeout}, tx.execCalls[0].args)
		assert.Contains(t, tx.execCalls[1].sql, "set_config('work_mem'")
		assert.Equal(t, []interface{}{analyticsWorkMem}, tx.execCalls[1].args)
		assert.Contains(t, tx.execCalls[2].sql, "set_config('jit'")
		assert.Equal(t, []interface{}{analyticsJIT}, tx.execCalls[2].args)
		assert.True(t, tx.commitCalled)
		assert.False(t, tx.rollbackCalled)
		statements = append(statements, tx.execStatements...)
	}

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
		assert.Equal(t, 1, countSQL(statements, "DELETE FROM "+table))
		assert.Equal(t, 1, countSQL(statements, "INSERT INTO "+table))
	}
	require.Len(t, baseDB.execCalls, 1)
	assert.Contains(t, baseDB.execCalls[0].sql, "DELETE FROM indicator_response_cache")

	byYearCall := findExecCall(transactions, "INSERT INTO analytics_indicators_by_year")
	require.NotNil(t, byYearCall)
	assert.Contains(t, byYearCall.args, analyticsPendingStatus)
	byRegionCall := findExecCall(transactions, "INSERT INTO analytics_indicators_by_region")
	require.NotNil(t, byRegionCall)
	assert.Contains(t, byRegionCall.args, analyticsPendingStatus)
	companyCall := findExecCall(transactions, "INSERT INTO analytics_company_indicator_counts")
	require.NotNil(t, companyCall)
	assert.Equal(t, []interface{}{analyticsPendingStatus}, companyCall.args)
	yearlyCompanyCall := findExecCall(transactions, "INSERT INTO analytics_company_indicator_yearly_counts")
	require.NotNil(t, yearlyCompanyCall)
	assert.Equal(t, []interface{}{analyticsPendingStatus}, yearlyCompanyCall.args)
}

func TestService_RefreshAll_RollsBackFailedAggregateAndContinues(t *testing.T) {
	t.Parallel()

	var transactions []*mockTx
	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			tx := &mockTx{
				execFunc: func(_ context.Context, sql string, _ ...interface{}) (pgconn.CommandTag, error) {
					if strings.Contains(sql, "INSERT INTO analytics_market_stats") {
						return pgconn.CommandTag{}, errors.New("analytics refresh failure")
					}
					return pgconn.CommandTag{}, nil
				},
			}
			transactions = append(transactions, tx)
			return tx, nil
		},
	}
	baseDB := &baseQueryDB{}
	svc := NewService(db.New(baseDB), pool, func(tx pgx.Tx) Queries {
		return db.New(tx)
	})

	err := svc.RefreshAll(t.Context(), serviceconfig.DefaultBusinessConfig())
	require.Error(t, err)

	require.Len(t, transactions, 9)
	assert.True(t, transactions[0].rollbackCalled)
	assert.False(t, transactions[0].commitCalled)
	for _, tx := range transactions[1:] {
		assert.True(t, tx.commitCalled)
		assert.False(t, tx.rollbackCalled)
	}
	assert.Empty(t, baseDB.execCalls)
}

func findExecCall(transactions []*mockTx, needle string) *execCall {
	for _, tx := range transactions {
		for i := range tx.execCalls {
			if strings.Contains(tx.execCalls[i].sql, needle) {
				return &tx.execCalls[i]
			}
		}
	}
	return nil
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

type execCall struct {
	sql  string
	args []interface{}
}

type mockTx struct {
	execFunc     func(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
	commitFunc   func(context.Context) error
	rollbackFunc func(context.Context) error

	execCalls      []execCall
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
	m.execCalls = append(m.execCalls, execCall{sql: sql, args: args})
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
	execFunc  func(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
	execCalls []execCall
}

func (m *baseQueryDB) Exec(
	ctx context.Context,
	sql string,
	args ...interface{},
) (pgconn.CommandTag, error) {
	m.execCalls = append(m.execCalls, execCall{sql: sql, args: args})
	if m.execFunc != nil {
		return m.execFunc(ctx, sql, args...)
	}
	return pgconn.CommandTag{}, nil
}

func (m *baseQueryDB) Query(_ context.Context, _ string, _ ...interface{}) (pgx.Rows, error) {
	return nil, nil
}

func (m *baseQueryDB) QueryRow(_ context.Context, _ string, _ ...interface{}) pgx.Row {
	return nil
}
