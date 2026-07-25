package riskindicators

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	riskrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/risk_indicators"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

type unexpectedRiskIndicatorDB struct {
	calls int
}

func (d *unexpectedRiskIndicatorDB) Exec(
	context.Context,
	string,
	...interface{},
) (pgconn.CommandTag, error) {
	d.calls++
	return pgconn.CommandTag{}, errors.New("unexpected Exec")
}

func (d *unexpectedRiskIndicatorDB) Query(
	context.Context,
	string,
	...interface{},
) (pgx.Rows, error) {
	d.calls++
	return nil, errors.New("unexpected Query")
}

func (d *unexpectedRiskIndicatorDB) QueryRow(
	context.Context,
	string,
	...interface{},
) pgx.Row {
	d.calls++
	return unexpectedRiskIndicatorRow{}
}

type unexpectedRiskIndicatorRow struct{}

func (unexpectedRiskIndicatorRow) Scan(...any) error {
	return errors.New("unexpected Scan")
}

type updateRiskIndicatorDB struct {
	execQueries []string
	execErr     error
}

func (d *updateRiskIndicatorDB) Exec(
	_ context.Context,
	query string,
	_ ...interface{},
) (pgconn.CommandTag, error) {
	d.execQueries = append(d.execQueries, query)
	return pgconn.CommandTag{}, d.execErr
}

func (*updateRiskIndicatorDB) Query(
	context.Context,
	string,
	...interface{},
) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query")
}

func (*updateRiskIndicatorDB) QueryRow(
	_ context.Context,
	query string,
	_ ...interface{},
) pgx.Row {
	return comparisonRiskIndicatorRow{query: query}
}

type indicatorCacheInvalidationSpy struct {
	indicators []string
}

func (s *indicatorCacheInvalidationSpy) InvalidateIndicator(
	_ context.Context,
	indicator string,
) {
	s.indicators = append(s.indicators, indicator)
}

type homeSummaryInvalidationSpy struct {
	calls int
}

func (s *homeSummaryInvalidationSpy) InvalidateIndicatorSummaries() {
	s.calls++
}

type comparisonRiskIndicatorDB struct {
	listArgs   []any
	countArgs  []any
	targetArgs []any
	listOffset int64
	countCalls int
	groupSize  int32
	anomalyErr error
}

func (*comparisonRiskIndicatorDB) Exec(
	context.Context,
	string,
	...interface{},
) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("unexpected Exec")
}

func (d *comparisonRiskIndicatorDB) Query(
	_ context.Context,
	query string,
	args ...interface{},
) (pgx.Rows, error) {
	if !strings.Contains(query, "-- name: ListUnitQuantityAnomalyComparison") {
		return nil, errors.New("unexpected Query")
	}
	listOffset, ok := args[6].(int64)
	if !ok {
		return nil, errors.New("unexpected list offset type")
	}
	d.listOffset = listOffset
	d.listArgs = append([]any(nil), args...)
	return emptyRiskIndicatorRows{}, nil
}

func (d *comparisonRiskIndicatorDB) QueryRow(
	_ context.Context,
	query string,
	args ...interface{},
) pgx.Row {
	if strings.Contains(query, "-- name: CountUnitQuantityAnomalyComparison") {
		d.countCalls++
		d.countArgs = append([]any(nil), args...)
	}
	if strings.Contains(query, "-- name: GetUnitQuantityAnomalyForComparison") {
		d.targetArgs = append([]any(nil), args...)
	}
	return comparisonRiskIndicatorRow{
		query:      query,
		groupSize:  d.groupSize,
		anomalyErr: d.anomalyErr,
	}
}

type comparisonRiskIndicatorRow struct {
	query      string
	groupSize  int32
	anomalyErr error
}

func (r comparisonRiskIndicatorRow) Scan(dest ...any) error {
	switch {
	case strings.Contains(r.query, "-- name: CanAccessIndicator"):
		value, ok := dest[0].(*bool)
		if !ok {
			return errors.New("unexpected access destination type")
		}
		*value = true
	case strings.Contains(r.query, "-- name: GetUnitQuantityAnomalyForComparison") && r.anomalyErr != nil:
		return r.anomalyErr
	case strings.Contains(r.query, "-- name: CountUnitQuantityAnomalyComparison"):
		value, ok := dest[0].(*int64)
		if !ok {
			return errors.New("unexpected count destination type")
		}
		*value = 50
	default:
		for _, value := range dest {
			reflect.ValueOf(value).Elem().SetZero()
		}
		if strings.Contains(r.query, "-- name: GetUnitQuantityAnomalyForComparison") {
			contractID, contractOK := dest[3].(*int64)
			contractPlanID, planOK := dest[4].(*int64)
			year, yearOK := dest[15].(*int32)
			refEnstruCode, codeOK := dest[18].(*string)
			refUnitsCode, unitOK := dest[20].(*string)
			if !contractOK || !planOK || !yearOK || !codeOK || !unitOK {
				return errors.New("unexpected comparison target destination type")
			}
			*contractID = 101
			*contractPlanID = 202
			*year = 2023
			*refEnstruCode = "test-code"
			*refUnitsCode = "test-unit"
			groupSize, ok := dest[27].(*int32)
			if !ok {
				return errors.New("unexpected group size destination type")
			}
			*groupSize = r.groupSize
		}
	}
	return nil
}

type emptyRiskIndicatorRows struct{}

func (emptyRiskIndicatorRows) Close()     {}
func (emptyRiskIndicatorRows) Err() error { return nil }

func (emptyRiskIndicatorRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (emptyRiskIndicatorRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (emptyRiskIndicatorRows) Next() bool                                   { return false }
func (emptyRiskIndicatorRows) Scan(...any) error                            { return nil }
func (emptyRiskIndicatorRows) Values() ([]any, error)                       { return nil, nil }
func (emptyRiskIndicatorRows) RawValues() [][]byte                          { return nil }
func (emptyRiskIndicatorRows) Conn() *pgx.Conn                              { return nil }

func TestUnitQuantityComparisonMapsMissingAnomalyToNotFound(t *testing.T) {
	database := &comparisonRiskIndicatorDB{anomalyErr: pgx.ErrNoRows}
	service := NewService(riskrepo.NewRepository(db.New(database)), nil)
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID:   1,
		Username: "admin",
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
		Regions:  region.Regions{1},
	})

	_, _, _, err := service.GetUnitQuantityAnomalyComparison(ctx, 1, 1, 50, []int32{1})

	require.Error(t, err)
	var humanErr *human_error.HumanError
	require.ErrorAs(t, err, &humanErr)
	assert.Equal(t, connect.CodeNotFound, humanErr.ConnectCode())
	assert.Equal(t, "Аномалия не найдена", humanErr.Description())
	assert.Equal(t, []any{int64(1), []int32{1}}, database.targetArgs)
	assert.Zero(t, database.countCalls)
	assert.Empty(t, database.listArgs)
}

func TestProtectedUpdatesInvalidateIndicatorPersistentAndHomeLocalCaches(t *testing.T) {
	t.Parallel()

	database := &updateRiskIndicatorDB{}
	indicatorCache := &indicatorCacheInvalidationSpy{}
	homeSummary := &homeSummaryInvalidationSpy{}
	service := NewService(
		riskrepo.NewRepository(db.New(database)),
		nil,
		WithIndicatorCacheInvalidator(indicatorCache),
		WithHomeSummaryInvalidator(homeSummary),
	)
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 1, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin},
		Regions: region.Regions{region.Unspecified},
	})

	require.NoError(t, service.UpdateSeasonalYearEndSpike(ctx, UpdateRequest{ID: 1}))
	require.NoError(t, service.UpdateDuplicatePlanCost(ctx, UpdateRequest{ID: 2}))
	require.NoError(t, service.UpdateUnitQuantityAnomaly(ctx, UpdateRequest{ID: 3}))

	require.Len(t, database.execQueries, 3)
	assert.Contains(t, database.execQueries[0], "-- name: UpdateSeasonalYearEndSpikeStatus")
	assert.Contains(t, database.execQueries[1], "-- name: UpdateDuplicatePlanCostStatus")
	assert.Contains(t, database.execQueries[2], "-- name: UpdateUnitQuantityAnomalyStatus")
	assert.Equal(t, []string{
		IndicatorSeasonalYearEndSpike,
		IndicatorDuplicatePlanCosts,
		IndicatorUnitQuantityAnomalies,
	}, indicatorCache.indicators)
	assert.Equal(t, 3, homeSummary.calls)
}

func TestE2EProtectedUpdatesDoNotInvalidateOrdinaryCaches(t *testing.T) {
	t.Parallel()

	database := &updateRiskIndicatorDB{}
	indicatorCache := &indicatorCacheInvalidationSpy{}
	homeSummary := &homeSummaryInvalidationSpy{}
	service := NewService(
		riskrepo.NewRepository(db.New(database)),
		nil,
		WithIndicatorCacheInvalidator(indicatorCache),
		WithHomeSummaryInvalidator(homeSummary),
	)
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID:   1,
		Username: "admin",
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
		Regions:  region.Regions{region.Unspecified},
		IsE2E:    true,
		E2ERunID: "5d1c2c86-8529-44f7-8213-209059756f84",
	})

	require.NoError(t, service.UpdateSeasonalYearEndSpike(ctx, UpdateRequest{ID: 1}))
	assert.Empty(t, indicatorCache.indicators)
	assert.Zero(t, homeSummary.calls)
}

func TestProtectedUpdateFailureDoesNotInvalidateCaches(t *testing.T) {
	t.Parallel()

	database := &updateRiskIndicatorDB{execErr: errors.New("update failed")}
	indicatorCache := &indicatorCacheInvalidationSpy{}
	homeSummary := &homeSummaryInvalidationSpy{}
	service := NewService(
		riskrepo.NewRepository(db.New(database)),
		nil,
		WithIndicatorCacheInvalidator(indicatorCache),
		WithHomeSummaryInvalidator(homeSummary),
	)
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 1, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin},
		Regions: region.Regions{region.Unspecified},
	})

	err := service.UpdateSeasonalYearEndSpike(ctx, UpdateRequest{ID: 1})
	require.Error(t, err)
	assert.Empty(t, indicatorCache.indicators)
	assert.Zero(t, homeSummary.calls)
}

func TestUnitQuantityComparisonUsesStoredGroupSizeWithoutCountWhenUnrestricted(t *testing.T) {
	database := &comparisonRiskIndicatorDB{groupSize: 95887}
	service := NewService(riskrepo.NewRepository(db.New(database)), nil)
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID:   1,
		Username: "admin",
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
		Regions:  region.Regions{region.Unspecified},
	})

	_, positions, total, err := service.GetUnitQuantityAnomalyComparison(ctx, 1, 1, 100, nil)

	require.NoError(t, err)
	assert.Empty(t, positions)
	assert.Equal(t, 95887, total)
	assert.Zero(t, database.countCalls)
}

func TestUnitQuantityComparisonKeepsScopedTotalForOutOfRangePage(t *testing.T) {
	database := &comparisonRiskIndicatorDB{groupSize: 95887}
	service := NewService(riskrepo.NewRepository(db.New(database)), nil)
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID:   1,
		Username: "admin",
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
		Regions:  region.Regions{1},
	})

	_, positions, total, err := service.GetUnitQuantityAnomalyComparison(
		ctx,
		1,
		2,
		100,
		[]int32{1},
	)

	require.NoError(t, err)
	assert.Empty(t, positions)
	assert.Equal(t, 50, total)
	assert.Equal(t, 1, database.countCalls)
	assert.Equal(t, int64(100), database.listOffset)
	require.Equal(t, []any{int64(1), []int32{1}}, database.targetArgs)
	require.Equal(
		t,
		[]any{"test-code", "test-unit", int32(2023), []int32{1}},
		database.countArgs,
	)
	require.Equal(
		t,
		[]any{
			int64(202),
			int64(101),
			"test-code",
			"test-unit",
			int32(2023),
			[]int32{1},
			int64(100),
			int64(100),
		},
		database.listArgs,
	)
}

func TestUnitQuantityComparisonWidensPageBeforeOffsetMultiplication(t *testing.T) {
	database := &comparisonRiskIndicatorDB{groupSize: 95887}
	service := NewService(riskrepo.NewRepository(db.New(database)), nil)
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID:   1,
		Username: "admin",
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
		Regions:  region.Regions{region.Unspecified},
	})

	_, positions, total, err := service.GetUnitQuantityAnomalyComparison(
		ctx,
		1,
		2147483647,
		100,
		nil,
	)

	require.NoError(t, err)
	assert.Empty(t, positions)
	assert.Equal(t, 95887, total)
	assert.Equal(t, int64(214748364600), database.listOffset)
}

func TestSeasonalPaymentWindowUsesNextBusinessMidnight(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		now              time.Time
		wantExclusiveUTC time.Time
		wantBusinessDate string
	}{
		{
			name:             "before business midnight",
			now:              time.Date(2025, time.December, 31, 18, 59, 59, 0, time.UTC),
			wantExclusiveUTC: time.Date(2025, time.December, 31, 19, 0, 0, 0, time.UTC),
			wantBusinessDate: "2026-01-01",
		},
		{
			name:             "at business midnight",
			now:              time.Date(2025, time.December, 31, 19, 0, 0, 0, time.UTC),
			wantExclusiveUTC: time.Date(2026, time.January, 1, 19, 0, 0, 0, time.UTC),
			wantBusinessDate: "2026-01-02",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			minPaymentDate, asOfExclusive, err := seasonalPaymentWindow(tt.now)

			require.NoError(t, err)
			assert.Equal(t, seasonalMinPaymentDate, minPaymentDate.Format(time.DateOnly))
			assert.True(t, asOfExclusive.Equal(tt.wantExclusiveUTC))
			assert.Equal(t, seasonalBusinessTimezone, asOfExclusive.Location().String())
			assert.Equal(t, tt.wantBusinessDate, asOfExclusive.Format(time.DateOnly))
		})
	}
}

func TestSelectListSortRejectsUnsupportedFields(t *testing.T) {
	t.Parallel()

	field, asc := selectListSort(ListFilter{
		SortField: "DROP TABLE",
		SortAsc:   true,
		HasSort:   true,
	}, map[string]string{"ID": "ID"})

	assert.Nil(t, field)
	assert.Nil(t, asc)
}

func TestSeasonalContractsAggregatesLegacyPaymentsByContract(t *testing.T) {
	t.Parallel()

	contracts := seasonalContracts([]byte(`[
		{"contract_id":10,"plan_sum":100,"plan_created_at":"2025-12-01","normalized_description":"Payment for contract ABC"},
		{"contract_id":10,"plan_sum":250,"plan_created_at":"2025-12-15","normalized_description":"Payment for contract ABC"}
	]`))

	require.Len(t, contracts, 1)
	assert.Equal(t, int64(10), contracts[0].GetContractId())
	assert.Equal(t, "ABC", contracts[0].GetContractNumberSys())
	assert.Equal(t, 350.0, contracts[0].GetPaymentSum())
	require.Len(t, contracts[0].GetPayments(), 2)
}

func TestSeasonalContractsReadsTypedEvidence(t *testing.T) {
	t.Parallel()

	contracts := seasonalContracts(
		[]byte(
			`[{"contract_id":12,"contract_number_sys":"XYZ","payment_sum":90,"payments":[{"sum":40,"date":"2025-12-01"},{"sum":50,"date":"2025-12-02"}]}]`,
		),
	)

	require.Len(t, contracts, 1)
	assert.Equal(t, "XYZ", contracts[0].GetContractNumberSys())
	assert.Equal(t, 90.0, contracts[0].GetPaymentSum())
}

func TestSelectListSortReturnsSupportedField(t *testing.T) {
	t.Parallel()

	field, asc := selectListSort(ListFilter{
		SortField: "UNIT_PRICE",
		SortAsc:   false,
		HasSort:   true,
	}, map[string]string{"UNIT_PRICE": "UNIT_PRICE"})

	require.NotNil(t, field)
	require.NotNil(t, asc)
	assert.Equal(t, "UNIT_PRICE", *field)
	assert.False(t, *asc)
}

func TestAdminGatedRiskIndicatorPathsRejectNonAdminsBeforeFeatureFlags(t *testing.T) {
	t.Parallel()

	paths := []struct {
		name string
		call func(context.Context, *Service) error
	}{
		{name: "seasonal list", call: func(ctx context.Context, service *Service) error {
			_, _, _, err := service.ListSeasonalYearEndSpikes(ctx, ListFilter{})
			return err
		}},
		{name: "seasonal years", call: func(ctx context.Context, service *Service) error {
			_, err := service.ListSeasonalYearEndSpikeYears(ctx)
			return err
		}},
		{name: "seasonal process", call: func(ctx context.Context, service *Service) error {
			_, _, err := service.ProcessSeasonalYearEndSpikes(ctx)
			return err
		}},
		{name: "seasonal update", call: func(ctx context.Context, service *Service) error {
			return service.UpdateSeasonalYearEndSpike(ctx, UpdateRequest{})
		}},
		{name: "duplicate list", call: func(ctx context.Context, service *Service) error {
			_, _, _, err := service.ListDuplicatePlanCosts(ctx, ListFilter{})
			return err
		}},
		{name: "duplicate years", call: func(ctx context.Context, service *Service) error {
			_, err := service.ListDuplicatePlanCostYears(ctx)
			return err
		}},
		{name: "duplicate process", call: func(ctx context.Context, service *Service) error {
			_, _, err := service.ProcessDuplicatePlanCosts(ctx)
			return err
		}},
		{name: "duplicate update", call: func(ctx context.Context, service *Service) error {
			return service.UpdateDuplicatePlanCost(ctx, UpdateRequest{})
		}},
		{name: "unit quantity list", call: func(ctx context.Context, service *Service) error {
			_, _, _, err := service.ListUnitQuantityAnomalies(ctx, ListFilter{})
			return err
		}},
		{name: "unit quantity comparison", call: func(ctx context.Context, service *Service) error {
			_, _, _, err := service.GetUnitQuantityAnomalyComparison(ctx, 1, 1, 50, nil)
			return err
		}},
		{name: "unit quantity years", call: func(ctx context.Context, service *Service) error {
			_, err := service.ListUnitQuantityAnomalyYears(ctx)
			return err
		}},
		{name: "unit quantity process", call: func(ctx context.Context, service *Service) error {
			_, _, err := service.ProcessUnitQuantityAnomalies(ctx)
			return err
		}},
		{name: "unit quantity update", call: func(ctx context.Context, service *Service) error {
			return service.UpdateUnitQuantityAnomaly(ctx, UpdateRequest{})
		}},
	}
	roleCases := []struct {
		name string
		role auth.UserRole
	}{
		{name: "enabled explicitly for user", role: auth.UserRoleUser},
		{name: "enabled with empty roles for user", role: auth.UserRoleUser},
		{name: "enabled explicitly for viewer", role: auth.UserRoleViewer},
		{name: "enabled with empty roles for viewer", role: auth.UserRoleViewer},
	}

	for _, roleCase := range roleCases {
		for _, path := range paths {
			t.Run(roleCase.name+"/"+path.name, func(t *testing.T) {
				t.Parallel()

				database := &unexpectedRiskIndicatorDB{}
				service := NewService(riskrepo.NewRepository(db.New(database)), nil)
				ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					UserID: 1, Username: "non-admin", Roles: auth.UserRoles{roleCase.role},
				})

				err := path.call(ctx, service)

				require.Error(t, err)
				var humanErr *human_error.HumanError
				require.ErrorAs(t, err, &humanErr)
				assert.Equal(t, connect.CodePermissionDenied, humanErr.ConnectCode())
				assert.Equal(t, human_error.MsgAccessDeniedAdminRequired, humanErr.Description())
				assert.Zero(t, database.calls, "feature flag query must not run for non-admin")
			})
		}
	}
}

func TestUnitQuantityComparisonSQLContract(t *testing.T) {
	t.Parallel()

	query, err := os.ReadFile("../../../queries/risk_indicators.sql")
	require.NoError(t, err)
	sql := string(query)
	start := strings.Index(sql, "-- name: ListUnitQuantityAnomalyComparison")
	require.NotEqual(t, -1, start)
	end := strings.Index(sql[start:], "-- name: ProcessUnitQuantityAnomalies")
	require.NotEqual(t, -1, end)
	comparisonSQL := sql[start : start+end]

	assert.NotContains(t, comparisonSQL, "FROM indicators.unit_quantity_anomalies")
	assert.Contains(t, comparisonSQL, "suspicious AS MATERIALIZED")
	assert.Contains(t, comparisonSQL, "suspicious_page AS MATERIALIZED")
	assert.Contains(t, comparisonSQL, "page_ids AS MATERIALIZED")
	assert.Contains(
		t,
		comparisonSQL,
		"ORDER BY unit_price DESC, cp.id, cp.contract_id",
	)
	assert.Contains(t, comparisonSQL, "LIMIT GREATEST(")
	assert.Contains(t, comparisonSQL, "OFFSET GREATEST(")
	assert.Contains(
		t,
		comparisonSQL,
		"ORDER BY suspicious DESC, unit_price DESC, p.contract_plan_id, p.contract_id",
	)
	pageIndex := strings.Index(comparisonSQL, "page AS MATERIALIZED")
	companyIndex := strings.Index(comparisonSQL, "LEFT JOIN LATERAL")
	assert.Greater(t, pageIndex, -1)
	assert.Greater(t, companyIndex, pageIndex)
	assert.Contains(t, comparisonSQL, "AND c.fin_year = sqlc.arg('year')::int")
	assert.Contains(t, comparisonSQL, "AND c.id = c.root_id")
	assert.Contains(t, comparisonSQL, "AND c.parent_id = 0")
	assert.Contains(t, comparisonSQL, "AND c.ref_contract_year_type_id = 1")
	assert.Contains(t, comparisonSQL, "AND c.ref_contract_type_id = 1")
	assert.Contains(t, comparisonSQL, "AND COALESCE(cp.is_deleted, 0) = 0")
	assert.Contains(t, comparisonSQL, "AND COALESCE(cp.is_active, 1) <> 0")
	assert.Contains(t, comparisonSQL, "AND cp.count IS NOT NULL AND cp.count > 0")
	assert.Contains(
		t,
		comparisonSQL,
		"AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) > 0",
	)
	assert.Contains(
		t,
		comparisonSQL,
		"AND (sqlc.narg('region_ids')::int[] IS NULL OR c.region_id = ANY(sqlc.narg('region_ids')))",
	)
	assert.NotContains(t, comparisonSQL, "pln_point_year")
	assert.NotContains(t, comparisonSQL, "cp.price > 0")
}

func TestRiskIndicatorProcessingSQLContracts(t *testing.T) {
	t.Parallel()

	query, err := os.ReadFile("../../../queries/risk_indicators.sql")
	require.NoError(t, err)
	sql := string(query)

	assert.Equal(t, 3, strings.Count(sql, "AT TIME ZONE sqlc.arg('business_timezone')::text"))
	assert.Contains(t, sql, "p.pay_date >= sqlc.arg('min_payment_date')::date")
	assert.Contains(t, sql, "p.pay_date < sqlc.arg('as_of_exclusive')::timestamptz")
	assert.NotContains(t, sql, "Asia/Almaty")
	assert.NotContains(t, sql, "DATE '2000-01-01'")
	assert.NotContains(t, sql, "INTERVAL '1 day'")
	assert.Contains(t, sql, "COALESCE(cp.is_deleted, 0) = 0")
	assert.Contains(t, sql, "COALESCE(cp.is_active, 1) <> 0")
	assert.Contains(t, sql, "SUM(plan_sum) AS duplicate_sum")
	assert.Contains(
		t,
		sql,
		"pi.normalized_quantity IS NOT DISTINCT FROM v.normalized_quantity",
	)
	assert.NotContains(
		t,
		sql,
		"WHERE c.ref_contract_year_type_id = 1\n        AND c.ref_contract_type_id = 1\n        AND c.contract_sum > 0\n        AND c.crdate IS NOT NULL\n    ORDER BY c.root_id",
	)
	assert.Equal(
		t,
		3,
		strings.Count(sql, "(SELECT COUNT(*) FROM valid)::bigint AS processed_count"),
	)
}

func TestEvidenceListParsesProcessingEvidenceArrays(t *testing.T) {
	t.Parallel()

	raw := []byte(
		`[{"contract_id":42,"contract_plan_id":7,"ref_enstru_code":"123","ref_enstru_name":"Cable","ref_units_code":"M","plan_quantity":1000,"plan_price":25,"plan_sum":25000,"prepayment":5000,"plan_created_at":"2026-01-02"}]`,
	)

	items := evidenceList(raw)

	require.Len(t, items, 1)
	item := items[0]
	assert.Equal(t, int64(42), item.GetContractId())
	assert.Equal(t, int64(7), item.GetContractPlanId())
	assert.Equal(t, "123", item.GetRefEnstruCode())
	assert.Equal(t, "Cable", item.GetRefEnstruName())
	assert.Equal(t, "M", item.GetRefUnitsCode())
	assert.Equal(t, 1000.0, item.GetPlanQuantity())
	assert.Equal(t, 25.0, item.GetPlanPrice())
	assert.Equal(t, 25000.0, item.GetPlanSum())
	assert.Equal(t, 5000.0, item.GetPrepayment())
}

func TestDuplicatePriceUsesTotalDuplicateCost(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 12500.0, duplicatePrice(25000, 2))
	assert.Zero(t, duplicatePrice(25000, 0))
}
