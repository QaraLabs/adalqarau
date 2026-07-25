package companyindicators

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	expectedIndicatorSummaryRowQueryCount  = 1
	expectedIndicatorSummaryRowsQueryCount = 3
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

type statusFilterRowsStub struct {
	values  []string
	index   int
	scanErr error
	rowsErr error
}

func (*statusFilterRowsStub) Close() {}

func (r *statusFilterRowsStub) Err() error { return r.rowsErr }

func (*statusFilterRowsStub) CommandTag() pgconn.CommandTag { return pgconn.CommandTag{} }

func (*statusFilterRowsStub) FieldDescriptions() []pgconn.FieldDescription { return nil }

func (r *statusFilterRowsStub) Next() bool {
	if r.index >= len(r.values) {
		return false
	}
	r.index++
	return true
}

func (r *statusFilterRowsStub) Scan(dest ...any) error {
	if r.scanErr != nil {
		return r.scanErr
	}
	value, ok := dest[0].(*string)
	if !ok || r.index == 0 || r.index > len(r.values) {
		return errors.New("unexpected call to Scan")
	}
	*value = r.values[r.index-1]
	return nil
}

func (*statusFilterRowsStub) Values() ([]any, error) { return nil, nil }

func (*statusFilterRowsStub) RawValues() [][]byte { return nil }

func (*statusFilterRowsStub) Conn() *pgx.Conn { return nil }

type recordedCall struct {
	query string
	args  []any
}

type statusFilterPoolStub struct {
	queryCalls     []recordedCall
	rowCalls       []recordedCall
	accessQueryErr error
	accessScanErr  error
	accessRowsErr  error
}

func (p *statusFilterPoolStub) Query(
	_ context.Context,
	query string,
	args ...any,
) (pgx.Rows, error) {
	p.queryCalls = append(p.queryCalls, recordedCall{query: query, args: args})
	if strings.Contains(query, "FROM indicator_access_flags") {
		if p.accessQueryErr != nil {
			return nil, p.accessQueryErr
		}
		roleIDs, _ := args[1].([]int32)
		if len(roleIDs) == 0 || roleIDs[0] != int32(auth.UserRoleAdmin) {
			return &statusFilterRowsStub{}, nil
		}
		return &statusFilterRowsStub{values: []string{
			"seasonal_year_end_spike",
			"duplicate_plan_costs",
			"unit_quantity_anomalies",
		}, scanErr: p.accessScanErr, rowsErr: p.accessRowsErr}, nil
	}
	return &statusFilterRowsStub{}, nil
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

	accessFlagsCall := pool.queryCalls[0]
	assert.Contains(t, accessFlagsCall.query, "indicator_access_flags")

	yearlyCall := pool.queryCalls[1]
	assert.Contains(t, yearlyCall.query, "analytics_company_indicator_yearly_counts")
	assert.Equal(t, []any{bin}, yearlyCall.args)

	activeStandaloneCall := pool.queryCalls[2]
	assert.Contains(t, activeStandaloneCall.query, "seasonal_year_end_spike")
	assert.Contains(t, activeStandaloneCall.query, "duplicate_plan_costs")
	assert.Contains(t, activeStandaloneCall.query, "unit_quantity_anomalies")
	require.Len(t, activeStandaloneCall.args, 6)
	assert.Equal(t, seasonalYearEndSpikeKey, activeStandaloneCall.args[0])
	assert.Equal(t, int32(inReviewStatus), activeStandaloneCall.args[1])
	assert.Equal(t, bin, activeStandaloneCall.args[2])
	assert.Equal(t, duplicatePlanCostsKey, activeStandaloneCall.args[3])
	assert.Equal(t, unitQuantityAnomaliesKey, activeStandaloneCall.args[4])
	assert.ElementsMatch(t, adminGatedIndicatorKeys(), activeStandaloneCall.args[5])
}

func TestRepository_GetCompanyIndicatorsSummary_UsesCachedIndicatorCounts(t *testing.T) {
	t.Parallel()

	bin := "060140010653"
	pool := &statusFilterPoolStub{}
	repo := NewCompanyIndicatorsRepository(db.New(pool))

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Roles: auth.UserRoles{auth.UserRoleAdmin},
	})
	summary, err := repo.GetCompanyIndicatorsSummary(ctx, bin, 0)

	require.NoError(t, err)
	require.NotNil(t, summary)
	assertUsesCompanyIndicatorCountsCache(t, pool, bin)
}

func TestRepository_GetCompanyIndicatorsSummary_CacheIsSegmentedByAccess(t *testing.T) {
	t.Parallel()

	pool := &statusFilterPoolStub{}
	repo := NewCompanyIndicatorsRepository(db.New(pool))
	adminCtx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Roles: auth.UserRoles{auth.UserRoleAdmin},
	})
	userCtx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Roles: auth.UserRoles{auth.UserRoleUser},
	})

	adminSummary, err := repo.GetCompanyIndicatorsSummary(adminCtx, "060140010653", 2024)
	require.NoError(t, err)
	userSummary, err := repo.GetCompanyIndicatorsSummary(userCtx, "060140010653", 2024)
	require.NoError(t, err)

	assert.NotSame(t, adminSummary, userSummary)
	assert.Len(t, repo.summaryCache, 2)
	require.Len(t, pool.rowCalls, 2)
}

func TestRepository_GetCompanyIndicatorsAll_UsesIntegerStatusArguments(t *testing.T) {
	t.Parallel()

	pool := &statusFilterPoolStub{}
	repo := NewCompanyIndicatorsRepository(db.New(pool))

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Roles: auth.UserRoles{auth.UserRoleAdmin},
	})
	appearances, err := repo.GetCompanyIndicators(
		ctx,
		"060140010653",
		0,
		func() *pbshared.SortIndicator { return nil }(),
		0,
		0,
	)

	require.NoError(t, err)
	assert.Empty(t, appearances)
	require.Len(t, pool.queryCalls, expectedIndicatorListQueryCount)
	assertUsesIntegerInReviewStatus(t, pool.queryCalls[1:])
}

func TestRepository_IndicatorAccessErrorsPropagateToDetailsAndSummary(t *testing.T) {
	t.Parallel()

	testErr := errors.New("access flags failed")
	phases := []struct {
		name      string
		configure func(*statusFilterPoolStub)
	}{
		{
			name: "query",
			configure: func(pool *statusFilterPoolStub) {
				pool.accessQueryErr = testErr
			},
		},
		{
			name: "scan",
			configure: func(pool *statusFilterPoolStub) {
				pool.accessScanErr = testErr
			},
		},
		{
			name: "rows",
			configure: func(pool *statusFilterPoolStub) {
				pool.accessRowsErr = testErr
			},
		},
	}

	callers := []struct {
		name string
		call func(context.Context, *Repository) error
	}{
		{
			name: "details",
			call: func(ctx context.Context, repo *Repository) error {
				indicator := pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE
				_, err := repo.GetCompanyIndicators(ctx, "060140010653", 2024, &indicator, 10, 0)
				return err
			},
		},
		{
			name: "summary",
			call: func(ctx context.Context, repo *Repository) error {
				_, err := repo.GetCompanyIndicatorsSummary(ctx, "060140010653", 2024)
				return err
			},
		},
	}

	for _, caller := range callers {
		for _, phase := range phases {
			t.Run(caller.name+"_"+phase.name, func(t *testing.T) {
				t.Parallel()

				pool := &statusFilterPoolStub{}
				phase.configure(pool)
				repo := NewCompanyIndicatorsRepository(db.New(pool))
				ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Roles: auth.UserRoles{auth.UserRoleAdmin},
				})

				err := caller.call(ctx, repo)

				require.Error(t, err)
				assert.ErrorIs(t, err, testErr)
			})
		}
	}
}

func TestRepository_AdminGatedIndicatorsAreExcludedWithoutAdminRole(t *testing.T) {
	t.Parallel()

	pool := &statusFilterPoolStub{}
	repo := NewCompanyIndicatorsRepository(db.New(pool))
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Roles: auth.UserRoles{auth.UserRoleUser},
	})

	appearances, err := repo.GetCompanyIndicators(ctx, "060140010653", 0, nil, 0, 0)

	require.NoError(t, err)
	assert.Empty(t, appearances)
	require.Len(t, pool.queryCalls, expectedIndicatorListQueryCount-4)
	for _, call := range pool.queryCalls {
		assert.NotContains(t, call.query, "seasonal_year_end_spike")
		assert.NotContains(t, call.query, "duplicate_plan_costs")
		assert.NotContains(t, call.query, "unit_quantity_anomalies")
	}
}
