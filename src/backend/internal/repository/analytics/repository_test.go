package analytics

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_RefreshAll_UsesOneSynchronizedTransaction(t *testing.T) {
	t.Parallel()

	var transactions []*mockTx
	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			tx := &mockTx{jointBiddersReady: true}
			transactions = append(transactions, tx)
			return tx, nil
		},
	}
	baseDB := &baseQueryDB{}
	svc := NewRepository(db.New(baseDB), pool, func(tx pgx.Tx) Queries {
		return db.New(tx)
	})

	err := svc.RefreshAll(t.Context(), serviceconfig.DefaultBusinessConfig())
	require.NoError(t, err)

	require.Len(t, transactions, 1)
	assert.Len(t, pool.begun, 1)
	tx := transactions[0]
	assert.Contains(t, tx.execCalls[0].sql, "set_config('statement_timeout'")
	assert.Equal(t, []any{analyticsStatementTimeout}, tx.execCalls[0].args)
	assert.Contains(t, tx.execCalls[1].sql, "set_config('work_mem'")
	assert.Equal(t, []any{analyticsWorkMem}, tx.execCalls[1].args)
	assert.Contains(t, tx.execCalls[2].sql, "set_config('jit'")
	assert.Equal(t, []any{analyticsJIT}, tx.execCalls[2].args)
	assert.Contains(t, tx.queryRowSQL, "pg_advisory_xact_lock(4724891851170)")
	assert.True(t, tx.commitCalled)
	assert.False(t, tx.rollbackCalled)
	statements := tx.execStatements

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
		statement := findSQL(statements, "INSERT INTO "+table)
		require.NotEmpty(t, statement)
		assert.Contains(t, statement, "desired (")
		assert.Contains(t, statement, "UPDATE "+table+" AS existing")
		assert.Contains(t, statement, "WHERE NOT EXISTS")
		assert.Contains(t, statement, "ON CONFLICT")
		assert.Contains(t, statement, "IS DISTINCT FROM")
		assert.Contains(t, statement, "DELETE FROM "+table+" AS existing")
		assert.Less(t, strings.Index(statement, "INSERT INTO "+table), strings.Index(statement, "DELETE FROM "+table))
	}
	for _, table := range []string{
		"analytics_company_risk_yearly",
		"analytics_company_risk_monthly",
	} {
		statement := findSQL(statements, "INSERT INTO "+table)
		require.NotEmpty(t, statement)
		assert.Contains(t, statement, "UPDATE "+table+" AS existing")
		assert.Contains(t, statement, "DELETE FROM "+table+" AS existing")
	}
	assert.Empty(t, baseDB.execCalls)

	byYearCall := findExecCall(transactions, "INSERT INTO analytics_indicators_by_year")
	require.NotNil(t, byYearCall)
	byRegionCall := findExecCall(transactions, "INSERT INTO analytics_indicators_by_region")
	require.NotNil(t, byRegionCall)
	companyCall := findExecCall(transactions, "INSERT INTO analytics_company_indicator_counts")
	require.NotNil(t, companyCall)
	assert.Empty(t, companyCall.args)
	yearlyCompanyCall := findExecCall(transactions, "INSERT INTO analytics_company_indicator_yearly_counts")
	require.NotNil(t, yearlyCompanyCall)
	assert.Empty(t, yearlyCompanyCall.args)
}

func TestService_RefreshAll_RollsBackEntirePublicationOnFailure(t *testing.T) {
	t.Parallel()

	var transactions []*mockTx
	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			tx := &mockTx{
				jointBiddersReady: true,
				execFunc: func(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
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
	svc := NewRepository(db.New(baseDB), pool, func(tx pgx.Tx) Queries {
		return db.New(tx)
	})

	err := svc.RefreshAll(t.Context(), serviceconfig.DefaultBusinessConfig())
	require.Error(t, err)

	require.Len(t, transactions, 1)
	assert.True(t, transactions[0].rollbackCalled)
	assert.False(t, transactions[0].commitCalled)
	assert.Empty(t, baseDB.execCalls)
}

func TestService_RefreshAll_PropagatesTransactionErrors(t *testing.T) {
	for _, stage := range []string{"begin", "commit"} {
		t.Run(stage, func(t *testing.T) {
			failure := errors.New(stage + " failed")
			tx := &mockTx{jointBiddersReady: true}
			pool := &mockPool{beginFunc: func(context.Context) (pgx.Tx, error) {
				if stage == "begin" {
					return nil, failure
				}
				return tx, nil
			}}
			if stage == "commit" {
				tx.commitFunc = func(context.Context) error { return failure }
			}
			repository := NewRepository(db.New(&baseQueryDB{}), pool, func(pgx.Tx) Queries { return db.New(tx) })
			err := repository.RefreshAll(t.Context(), serviceconfig.DefaultBusinessConfig())
			require.ErrorIs(t, err, failure)
			require.ErrorContains(t, err, "analytics refresh transaction")
			assert.Equal(t, stage == "commit", tx.rollbackCalled)
		})
	}
}

func TestService_RefreshAll_RejectsBuildingJointBidderRunInsideTransaction(t *testing.T) {
	t.Parallel()

	tx := &mockTx{jointBiddersReady: false}
	pool := &mockPool{beginFunc: func(context.Context) (pgx.Tx, error) { return tx, nil }}
	svc := NewRepository(db.New(&baseQueryDB{}), pool, func(pgx.Tx) Queries { return db.New(tx) })

	err := svc.RefreshAll(t.Context(), serviceconfig.DefaultBusinessConfig())
	require.ErrorContains(t, err, "joint-bidder recalculation is not published")
	assert.True(t, tx.rollbackCalled)
	assert.False(t, tx.commitCalled)
	assert.Equal(t, 3, len(tx.execCalls))
}

func TestService_RefreshRiskIndicators_DoesNotWaitForJointBidderPublication(t *testing.T) {
	t.Parallel()

	tx := &mockTx{jointBiddersReady: false}
	pool := &mockPool{beginFunc: func(context.Context) (pgx.Tx, error) { return tx, nil }}
	svc := NewRepository(db.New(&baseQueryDB{}), pool, func(pgx.Tx) Queries { return db.New(tx) })

	err := svc.RefreshRiskIndicators(t.Context())
	require.NoError(t, err)
	assert.True(t, tx.commitCalled)
	assert.Empty(t, tx.queryRowSQL)
	assert.Empty(t, findSQL(tx.execStatements, "INSERT INTO analytics_market_stats"))
	for _, table := range []string{
		"analytics_indicators_by_year",
		"analytics_indicators_by_region",
		"analytics_company_indicator_counts",
		"analytics_company_indicator_yearly_counts",
		"analytics_company_risk_yearly",
		"analytics_company_risk_monthly",
	} {
		assert.NotEmpty(t, findSQL(tx.execStatements, "INSERT INTO "+table))
	}
}

func TestService_RefreshMarketStats_DoesNotWaitForJointBidderPublication(t *testing.T) {
	t.Parallel()

	tx := &mockTx{jointBiddersReady: false}
	pool := &mockPool{beginFunc: func(context.Context) (pgx.Tx, error) { return tx, nil }}
	svc := NewRepository(db.New(&baseQueryDB{}), pool, func(pgx.Tx) Queries { return db.New(tx) })

	err := svc.RefreshMarketStats(t.Context(), serviceconfig.DefaultBusinessConfig())
	require.NoError(t, err)
	assert.True(t, tx.commitCalled)
	assert.Empty(t, tx.queryRowSQL)
	assert.NotEmpty(t, findSQL(tx.execStatements, "INSERT INTO analytics_market_stats"))
	assert.Empty(t, findSQL(tx.execStatements, "INSERT INTO analytics_indicators_by_year"))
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

func findSQL(statements []string, needle string) string {
	for _, statement := range statements {
		if strings.Contains(statement, needle) {
			return statement
		}
	}
	return ""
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
	args []any
}

type mockTx struct {
	execFunc     func(context.Context, string, ...any) (pgconn.CommandTag, error)
	commitFunc   func(context.Context) error
	rollbackFunc func(context.Context) error

	execCalls         []execCall
	execStatements    []string
	queryRowSQL       string
	jointBiddersReady bool
	commitCalled      bool
	rollbackCalled    bool
	closed            bool
}

func (m *mockTx) Begin(_ context.Context) (pgx.Tx, error) {
	return nil, errors.New("not implemented")
}

func (m *mockTx) Commit(ctx context.Context) error {
	m.commitCalled = true
	if m.commitFunc != nil {
		return m.commitFunc(ctx)
	}
	m.closed = true
	return nil
}

func (m *mockTx) Rollback(ctx context.Context) error {
	if m.closed {
		return pgx.ErrTxClosed
	}
	m.closed = true
	m.rollbackCalled = true
	if m.rollbackFunc != nil {
		return m.rollbackFunc(ctx)
	}
	return nil
}

func (m *mockTx) Exec(
	ctx context.Context,
	sql string,
	args ...any,
) (pgconn.CommandTag, error) {
	m.execCalls = append(m.execCalls, execCall{sql: sql, args: args})
	m.execStatements = append(m.execStatements, sql)
	if m.execFunc != nil {
		return m.execFunc(ctx, sql, args...)
	}
	return pgconn.CommandTag{}, nil
}

func (m *mockTx) Query(_ context.Context, _ string, _ ...any) (pgx.Rows, error) {
	return nil, errors.New("not implemented")
}

func (m *mockTx) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	m.queryRowSQL = sql
	return boolRow{value: m.jointBiddersReady}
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

type boolRow struct {
	value bool
}

func (r boolRow) Scan(dest ...any) error {
	value, ok := dest[0].(*bool)
	if !ok {
		return fmt.Errorf("scan destination is %T, want *bool", dest[0])
	}
	*value = r.value
	return nil
}

type baseQueryDB struct {
	execFunc  func(context.Context, string, ...any) (pgconn.CommandTag, error)
	execCalls []execCall
}

func (m *baseQueryDB) Exec(
	ctx context.Context,
	sql string,
	args ...any,
) (pgconn.CommandTag, error) {
	m.execCalls = append(m.execCalls, execCall{sql: sql, args: args})
	if m.execFunc != nil {
		return m.execFunc(ctx, sql, args...)
	}
	return pgconn.CommandTag{}, nil
}

func (m *baseQueryDB) Query(_ context.Context, _ string, _ ...any) (pgx.Rows, error) {
	return nil, nil
}

func (m *baseQueryDB) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row {
	return nil
}
