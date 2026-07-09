package companyindicators

import (
	"context"
	"errors"
	"testing"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	expectedIndicatorSummaryRowQueryCount  = 1
	expectedIndicatorSummaryRowsQueryCount = 2
	expectedIndicatorListQueryCount        = 13
)

type statusFilterRowStub struct{}

func (statusFilterRowStub) Scan(dest ...any) error {
	count, ok := dest[0].(*int32)
	if !ok {
		return errors.New("unexpected scan destination")
	}

	*count = 0
	return nil
}

type statusFilterRowsStub struct{}

func (statusFilterRowsStub) Close() {}

func (statusFilterRowsStub) Err() error { return nil }

func (statusFilterRowsStub) CommandTag() pgconn.CommandTag { return pgconn.CommandTag{} }

func (statusFilterRowsStub) FieldDescriptions() []pgconn.FieldDescription { return nil }

func (statusFilterRowsStub) Next() bool { return false }

func (statusFilterRowsStub) Scan(...any) error { return errors.New("unexpected call to Scan") }

func (statusFilterRowsStub) Values() ([]any, error) { return nil, nil }

func (statusFilterRowsStub) RawValues() [][]byte { return nil }

func (statusFilterRowsStub) Conn() *pgx.Conn { return nil }

type recordedCall struct {
	query string
	args  []any
}

type statusFilterPoolStub struct {
	queryCalls []recordedCall
	rowCalls   []recordedCall
}

func (p *statusFilterPoolStub) Query(
	_ context.Context,
	query string,
	args ...any,
) (pgx.Rows, error) {
	p.queryCalls = append(p.queryCalls, recordedCall{query: query, args: args})
	return statusFilterRowsStub{}, nil
}

func (p *statusFilterPoolStub) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	p.rowCalls = append(p.rowCalls, recordedCall{query: query, args: args})
	return statusFilterRowStub{}
}

func (p *statusFilterPoolStub) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("unexpected call to Exec")
}

func (p *statusFilterPoolStub) Select(context.Context, any, string, ...any) error {
	return errors.New("unexpected call to Select")
}

func (p *statusFilterPoolStub) Begin(context.Context) (pgx.Tx, error) {
	return nil, errors.New("unexpected call to Begin")
}

func (p *statusFilterPoolStub) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return nil, errors.New("unexpected call to BeginTx")
}

func (p *statusFilterPoolStub) Close() {}

func (p *statusFilterPoolStub) Ping(context.Context) error {
	return errors.New("unexpected call to Ping")
}

func (p *statusFilterPoolStub) Acquire(context.Context) (*pgxpool.Conn, error) {
	return nil, errors.New("unexpected call to Acquire")
}

func (p *statusFilterPoolStub) AcquireFunc(context.Context, func(*pgxpool.Conn) error) error {
	return errors.New("unexpected call to AcquireFunc")
}

func (p *statusFilterPoolStub) AcquireAllIdle(context.Context) []*pgxpool.Conn {
	return nil
}

func (p *statusFilterPoolStub) Reset() {}

func (p *statusFilterPoolStub) Config() *pgxpool.Config { return nil }

func (p *statusFilterPoolStub) Stat() *pgxpool.Stat { return nil }

func assertUsesIntegerInReviewStatus(t *testing.T, calls []recordedCall) {
	t.Helper()

	require.NotEmpty(t, calls)

	for _, call := range calls {
		assert.NotEmpty(t, call.query)

		foundInReviewStatus := false
		for _, arg := range call.args {
			assert.NotEqual(t, "На рассмотрении", arg)
			if isInReviewStatusArg(arg) {
				foundInReviewStatus = true
			}
		}

		assert.True(t, foundInReviewStatus, "expected integer in-review status in query args")
	}
}

func isInReviewStatusArg(arg any) bool {
	switch value := arg.(type) {
	case int:
		return value == inReviewStatus
	case int32:
		return value == int32(inReviewStatus)
	default:
		return false
	}
}

func assertUsesCompanyIndicatorCountsCache(t *testing.T, pool *statusFilterPoolStub, bin string) {
	t.Helper()

	require.Len(t, pool.rowCalls, expectedIndicatorSummaryRowQueryCount)
	require.Len(t, pool.queryCalls, expectedIndicatorSummaryRowsQueryCount)

	allTimeCall := pool.rowCalls[0]
	assert.Contains(t, allTimeCall.query, "analytics_company_indicator_counts")
	assert.Equal(t, []any{bin}, allTimeCall.args)

	yearlyCall := pool.queryCalls[0]
	assert.Contains(t, yearlyCall.query, "analytics_company_indicator_yearly_counts")
	assert.Equal(t, []any{bin}, yearlyCall.args)

	activeStandaloneCall := pool.queryCalls[1]
	assert.Contains(t, activeStandaloneCall.query, "seasonal_year_end_spike")
	assert.Contains(t, activeStandaloneCall.query, "duplicate_plan_costs")
	assert.Contains(t, activeStandaloneCall.query, "unit_quantity_anomalies")
	assert.Contains(t, activeStandaloneCall.query, "pre_payment_sum_multiplier")
	assert.Equal(t, []any{int32(inReviewStatus), bin}, activeStandaloneCall.args)
}

func TestRepository_GetCompanyIndicatorsSummary_UsesCachedIndicatorCounts(t *testing.T) {
	t.Parallel()

	bin := "060140010653"
	pool := &statusFilterPoolStub{}
	repo := NewCompanyIndicatorsRepository(pool)

	summary, err := repo.GetCompanyIndicatorsSummary(t.Context(), bin, 0)

	require.NoError(t, err)
	require.NotNil(t, summary)
	assertUsesCompanyIndicatorCountsCache(t, pool, bin)
}

func TestRepository_GetCompanyIndicatorsAll_UsesIntegerStatusArguments(t *testing.T) {
	t.Parallel()

	pool := &statusFilterPoolStub{}
	repo := NewCompanyIndicatorsRepository(pool)

	appearances, err := repo.GetCompanyIndicators(
		t.Context(),
		"060140010653",
		0,
		func() *pbshared.SortIndicator { return nil }(),
		0,
		0,
	)

	require.NoError(t, err)
	assert.Empty(t, appearances)
	require.Len(t, pool.queryCalls, expectedIndicatorListQueryCount)
	assertUsesIntegerInReviewStatus(t, pool.queryCalls)
}
