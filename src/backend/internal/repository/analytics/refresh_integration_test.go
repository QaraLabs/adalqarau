package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type analyticsRefreshParams struct {
	market            db.RefreshAnalyticsMarketStatsParams
	regional          db.RefreshAnalyticsRegionalTrendsParams
	indicatorIDs      []string
	indicatorLabels   []string
	tenderCompetition db.RefreshAnalyticsTenderCompetitionParams
	participant       db.RefreshAnalyticsParticipantDistributionParams
	byYear            db.RefreshAnalyticsIndicatorsByYearParams
	byRegion          db.RefreshAnalyticsIndicatorsByRegionParams
	partnership       db.RefreshAnalyticsPartnershipByTradeMethodParams
}

type capturedQuery struct {
	sql  string
	args []any
}

type refreshQueryTracer struct {
	mu      sync.Mutex
	queries map[string]capturedQuery
}

func (tracer *refreshQueryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if strings.HasPrefix(data.SQL, "-- name: RefreshAnalytics") {
		name := strings.Fields(strings.TrimPrefix(strings.SplitN(data.SQL, "\n", 2)[0], "-- name: "))[0]
		tracer.mu.Lock()
		tracer.queries[name] = capturedQuery{sql: data.SQL, args: append([]any(nil), data.Args...)}
		tracer.mu.Unlock()
	}
	return ctx
}

func (*refreshQueryTracer) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func newAnalyticsRefreshParams() analyticsRefreshParams {
	indicatorIDs, indicatorLabels := analyticsIndicatorCatalogParams()
	return analyticsRefreshParams{
		market: db.RefreshAnalyticsMarketStatsParams{
			MinYear: 2020, MaxYear: 2022, IndicatorSumThreshold: 10_000_000,
			AnomalousPriceMinPrice: 100_000, DirectProcurementPatterns: []string{"%direct%"},
		},
		regional: db.RefreshAnalyticsRegionalTrendsParams{
			MinYear: 2020, MaxYear: 2022, IndicatorSumThreshold: 10_000_000,
			AnomalousPriceMinPrice: 100_000, DirectProcurementPatterns: []string{"%direct%"},
		},
		indicatorIDs:      indicatorIDs,
		indicatorLabels:   indicatorLabels,
		tenderCompetition: db.RefreshAnalyticsTenderCompetitionParams{MinYear: 2020, MaxYear: 2022, DirectProcurementMethods: []string{"direct purchase"}},
		participant:       db.RefreshAnalyticsParticipantDistributionParams{MaxParticipants: 10, DirectProcurementMethods: []string{"direct purchase"}},
		byYear: db.RefreshAnalyticsIndicatorsByYearParams{
			MinYear: 2020, MaxYear: 2022, IndicatorIds: indicatorIDs,
			IndicatorLabels: indicatorLabels,
		},
		byRegion: db.RefreshAnalyticsIndicatorsByRegionParams{
			MinYear: 2020, MaxYear: 2022, RegionNameFallback: "unknown", IndicatorIds: indicatorIDs,
			IndicatorLabels: indicatorLabels,
		},
		partnership: db.RefreshAnalyticsPartnershipByTradeMethodParams{MinYear: 2020, MaxYear: 2022},
	}
}

func refreshAllAnalytics(ctx context.Context, queries *db.Queries, params analyticsRefreshParams) error {
	refreshes := []func() error{
		func() error { return queries.RefreshAnalyticsMarketStats(ctx, params.market) },
		func() error { return queries.RefreshAnalyticsRegionalTrends(ctx, params.regional) },
		func() error { return queries.RefreshAnalyticsCompanyIndicatorCounts(ctx) },
		func() error { return queries.RefreshRoadmapCompanyIndicatorCounts(ctx) },
		func() error { return queries.RefreshAnalyticsCompanyIndicatorYearlyCounts(ctx) },
		func() error { return queries.RefreshAnalyticsTenderCompetition(ctx, params.tenderCompetition) },
		func() error { return queries.RefreshAnalyticsParticipantDistribution(ctx, params.participant) },
		func() error { return queries.RefreshAnalyticsIndicatorsByYear(ctx, params.byYear) },
		func() error {
			return queries.RefreshRoadmapAnalyticsIndicatorsByYear(ctx, db.RefreshRoadmapAnalyticsIndicatorsByYearParams{
				IndicatorIds: params.indicatorIDs, IndicatorLabels: params.indicatorLabels,
				MinYear: params.byYear.MinYear, MaxYear: params.byYear.MaxYear,
			})
		},
		func() error { return queries.RefreshAnalyticsIndicatorsByRegion(ctx, params.byRegion) },
		func() error {
			return queries.RefreshRoadmapAnalyticsIndicatorsByRegion(ctx, db.RefreshRoadmapAnalyticsIndicatorsByRegionParams{
				IndicatorIds: params.indicatorIDs, IndicatorLabels: params.indicatorLabels,
				MinYear: params.byRegion.MinYear, MaxYear: params.byRegion.MaxYear,
				RegionNameFallback: params.byRegion.RegionNameFallback,
			})
		},
		func() error { return queries.RefreshAnalyticsPartnershipByTradeMethod(ctx, params.partnership) },
	}
	for _, refresh := range refreshes {
		if err := refresh(); err != nil {
			return err
		}
	}
	return nil
}

func TestAnalyticsDifferentialRefresh_PostgreSQL(t *testing.T) {
	pool, tracer := newAnalyticsIntegrationDatabase(t)
	ctx := t.Context()
	createAnalyticsIntegrationSchema(t, pool)
	seedAnalyticsIntegrationData(t, pool)
	queries := db.New(pool)
	params := newAnalyticsRefreshParams()

	require.NoError(t, refreshAllAnalytics(ctx, queries, params))
	assertProjectionParityAndStaleDeletion(t, pool)
	assertPlainExplainPlans(t, pool, tracer)
	assertCompanyRoleExpansionParity(t, pool, queries)

	for _, table := range analyticsProjectionTables {
		_, err := pool.Exec(ctx, "UPDATE "+table+" SET updated_at = NULL")
		require.NoError(t, err)
	}
	before := projectionTupleVersions(t, pool)
	time.Sleep(10 * time.Millisecond)
	require.NoError(t, refreshAllAnalytics(ctx, queries, params))
	assert.Equal(t, before, projectionTupleVersions(t, pool), "NULL timestamps and otherwise equal tuples must remain untouched")

	t.Run("statement failure rolls back updates and deletes", func(t *testing.T) {
		_, err := pool.Exec(ctx, `CREATE FUNCTION fail_analytics_delete() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN RAISE EXCEPTION 'forced analytics delete failure'; END $$`)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, `CREATE TRIGGER fail_analytics_delete BEFORE DELETE ON analytics_market_stats
			FOR EACH ROW EXECUTE FUNCTION fail_analytics_delete()`)
		require.NoError(t, err)
		t.Cleanup(func() {
			_, _ = pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS fail_analytics_delete ON analytics_market_stats`)
			_, _ = pool.Exec(context.Background(), `DROP FUNCTION IF EXISTS fail_analytics_delete()`)
		})
		_, err = pool.Exec(ctx, `INSERT INTO analytics_market_stats
			VALUES (1999, 1, 1, 1, 1, 1, 1, 1, NULL)`)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, `INSERT INTO contracts
			(id, fin_year, region_id, customer_bin, supplier_bin, contract_sum, fakt_sum, fakt_trade_name, trd_buy_id)
			VALUES (999001, 2020, 1, 'rollback-c', 'rollback-s', 1, 1, 'competitive', 999001)`)
		require.NoError(t, err)
		beforeFailure := projectionTableState(t, pool, "analytics_market_stats")

		err = queries.RefreshAnalyticsMarketStats(ctx, params.market)
		require.ErrorContains(t, err, "forced analytics delete failure")
		assert.Equal(t, beforeFailure, projectionTableState(t, pool, "analytics_market_stats"))

		_, err = pool.Exec(ctx, `DROP TRIGGER fail_analytics_delete ON analytics_market_stats`)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, `DROP FUNCTION fail_analytics_delete()`)
		require.NoError(t, err)
		require.NoError(t, queries.RefreshAnalyticsMarketStats(ctx, params.market))
	})

	t.Run("concurrent reader sees atomic publication", func(t *testing.T) {
		var oldCount int
		require.NoError(t, pool.QueryRow(ctx, `SELECT total_count FROM analytics_company_indicator_counts WHERE bin = 'C000'`).Scan(&oldCount))

		tx, txErr := pool.Begin(ctx)
		require.NoError(t, txErr)
		t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
		_, txErr = tx.Exec(ctx, `INSERT INTO indicators.anomalous_prices
			(customer_bin, supplier_bin, hidden, year) VALUES ('C000', 'atomic-s', false, 2022)`)
		require.NoError(t, txErr)
		require.NoError(t, db.New(tx).RefreshAnalyticsCompanyIndicatorCounts(ctx))

		var duringCount int
		require.NoError(t, pool.QueryRow(ctx, `SELECT total_count FROM analytics_company_indicator_counts WHERE bin = 'C000'`).Scan(&duringCount))
		assert.Equal(t, oldCount, duringCount)
		require.NoError(t, tx.Commit(ctx))

		var publishedCount int
		require.NoError(t, pool.QueryRow(ctx, `SELECT total_count FROM analytics_company_indicator_counts WHERE bin = 'C000'`).Scan(&publishedCount))
		assert.Equal(t, oldCount+1, publishedCount)
	})

	t.Run("concurrent writers serialize without rewriting the same tuple", func(t *testing.T) {
		_, err := pool.Exec(ctx, `CREATE TABLE analytics_update_audit (fin_year int NOT NULL)`)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, `CREATE FUNCTION audit_analytics_update() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN
				PERFORM pg_sleep(0.1);
				INSERT INTO analytics_update_audit VALUES (NEW.fin_year);
				RETURN NEW;
			END $$`)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, `CREATE TRIGGER audit_analytics_update AFTER UPDATE ON analytics_market_stats
			FOR EACH ROW EXECUTE FUNCTION audit_analytics_update()`)
		require.NoError(t, err)
		t.Cleanup(func() {
			_, _ = pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS audit_analytics_update ON analytics_market_stats`)
			_, _ = pool.Exec(context.Background(), `DROP FUNCTION IF EXISTS audit_analytics_update()`)
		})
		_, err = pool.Exec(ctx, `INSERT INTO contracts
			(id, fin_year, region_id, customer_bin, supplier_bin, contract_sum, fakt_sum, fakt_trade_name, trd_buy_id)
			VALUES (999002, 2021, 1, 'concurrent-c', 'concurrent-s', 1, 1, 'competitive', 999002)`)
		require.NoError(t, err)

		start := make(chan struct{})
		errs := make(chan error, 2)
		for range 2 {
			go func() {
				<-start
				errs <- db.New(pool).RefreshAnalyticsMarketStats(ctx, params.market)
			}()
		}
		close(start)
		require.NoError(t, <-errs)
		require.NoError(t, <-errs)

		var updates int
		require.NoError(t, pool.QueryRow(ctx, `SELECT COUNT(*) FROM analytics_update_audit WHERE fin_year = 2021`).Scan(&updates))
		assert.Equal(t, 1, updates)
		beforeSerializedRefresh := projectionTableState(t, pool, "analytics_market_stats")
		require.NoError(t, queries.RefreshAnalyticsMarketStats(ctx, params.market))
		assert.Equal(t, beforeSerializedRefresh, projectionTableState(t, pool, "analytics_market_stats"))
	})

	t.Run("disappeared legacy and roadmap signals are cleared", func(t *testing.T) {
		_, err := pool.Exec(ctx, `INSERT INTO indicators.direct_award_concentration
			(id, contract_ids, customer_bin, supplier_bin, fin_year, hidden)
			VALUES (9999, ARRAY[12001], 'roadmap-only', 'roadmap-peer', 2022, false)`)
		require.NoError(t, err)
		require.NoError(t, refreshAllAnalytics(ctx, queries, params))
		beforeRoadmapRefresh := projectionTableState(t, pool, "analytics_company_indicator_counts")
		require.NoError(t, refreshAllAnalytics(ctx, queries, params))
		assert.Equal(t, beforeRoadmapRefresh, projectionTableState(t, pool, "analytics_company_indicator_counts"), "roadmap-only companies remain untouched")
		_, err = pool.Exec(ctx, `INSERT INTO indicators.contract_sum_increase
			(customer_bin, supplier_bin, hidden, year) VALUES ('roadmap-only', 'roadmap-only', false, 2022)`)
		require.NoError(t, err)
		require.NoError(t, refreshAllAnalytics(ctx, queries, params))
		_, err = pool.Exec(ctx, `DELETE FROM indicators.contract_sum_increase WHERE customer_bin = 'roadmap-only'`)
		require.NoError(t, err)
		require.NoError(t, refreshAllAnalytics(ctx, queries, params))
		var legacyCount, total int
		require.NoError(t, pool.QueryRow(ctx, `SELECT contract_sum_increase, total_count
			FROM analytics_company_indicator_counts WHERE bin = 'roadmap-only'`).Scan(&legacyCount, &total))
		assert.Zero(t, legacyCount)
		assert.Equal(t, 1, total, "roadmap signals survive legacy removal")

		for _, table := range []string{"direct_award_concentration", "repeated_need", "multi_supplier_fragmentation",
			"payment_without_act", "shared_supplier_contacts", "anomalous_prepayment"} {
			_, err = pool.Exec(ctx, "UPDATE indicators."+table+" SET hidden = true")
			require.NoError(t, err)
		}
		require.NoError(t, refreshAllAnalytics(ctx, queries, params))
		for _, table := range []string{"analytics_indicators_by_year", "analytics_indicators_by_region"} {
			var remaining int
			require.NoError(t, pool.QueryRow(ctx, "SELECT COUNT(*) FROM "+table+" WHERE indicator = ANY($1)", params.indicatorIDs[11:]).Scan(&remaining))
			assert.Zero(t, remaining, table)
		}
		require.NoError(t, pool.QueryRow(ctx, `SELECT total_count FROM analytics_company_indicator_counts WHERE bin = 'roadmap-only'`).Scan(&total))
		assert.Zero(t, total)
	})
}

func newAnalyticsIntegrationDatabase(t testing.TB) (*pgxpool.Pool, *refreshQueryTracer) {
	t.Helper()
	databaseURL := os.Getenv("ANALYTICS_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("ANALYTICS_TEST_DATABASE_URL is not set")
	}

	ctx := t.Context()
	adminPool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)
	database := fmt.Sprintf("analytics_test_%d", time.Now().UnixNano())
	_, err = adminPool.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{database}.Sanitize())
	require.NoError(t, err)

	tracer := &refreshQueryTracer{queries: make(map[string]capturedQuery)}
	config, err := pgxpool.ParseConfig(databaseURL)
	require.NoError(t, err)
	config.ConnConfig.Database = database
	config.ConnConfig.Tracer = tracer
	pool, err := pgxpool.NewWithConfig(ctx, config)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Close()
		_, _ = adminPool.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{database}.Sanitize()+" WITH (FORCE)")
		adminPool.Close()
	})
	return pool, tracer
}

func createAnalyticsIntegrationSchema(t testing.TB, pool *pgxpool.Pool) {
	t.Helper()
	statements := []string{
		`CREATE SCHEMA indicators`,
		`CREATE SCHEMA partnerships`,
		`CREATE TABLE contracts (
			id bigint PRIMARY KEY, fin_year int NOT NULL, region_id int NOT NULL,
			root_id bigint NOT NULL DEFAULT 0, parent_id bigint NOT NULL DEFAULT 0,
			customer_bin text, supplier_bin text, contract_sum double precision,
			fakt_sum double precision, fakt_trade_name text NOT NULL,
			fakt_trade_name_kk text NOT NULL DEFAULT '', trd_buy_id bigint NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE contract_plans (contract_id bigint NOT NULL, price double precision NOT NULL)`,
		`CREATE TABLE tender_participants (trd_buy_id bigint NOT NULL, supplier_bin text NOT NULL)`,
		`CREATE TABLE regions (region_id int PRIMARY KEY, values text[] NOT NULL)`,
		`CREATE TABLE analytics_market_stats (
			fin_year int PRIMARY KEY, contract_count bigint NOT NULL, unique_suppliers bigint NOT NULL,
			unique_customers bigint NOT NULL, contracts_10m_count bigint NOT NULL,
			direct_contracts_count bigint NOT NULL, items_100k_count bigint NOT NULL,
			unique_pairs_count bigint NOT NULL, updated_at timestamptz
		)`,
		`CREATE TABLE analytics_regional_trends (
			region_id int NOT NULL, fin_year int NOT NULL, contracts_count bigint NOT NULL,
			contracts_10m_count bigint NOT NULL, direct_contracts_count bigint NOT NULL,
			items_100k_count bigint NOT NULL, unique_pairs_count bigint NOT NULL,
			updated_at timestamptz, PRIMARY KEY (region_id, fin_year)
		)`,
		`CREATE TABLE analytics_company_indicator_counts (
			bin text PRIMARY KEY, contract_sum_increase int NOT NULL DEFAULT 0,
			partnership_intensity int NOT NULL DEFAULT 0, accelerated_payments int NOT NULL DEFAULT 0,
			super_dumping int NOT NULL DEFAULT 0, minimal_dumping int NOT NULL DEFAULT 0,
			joint_bidders int NOT NULL DEFAULT 0, joint_bidders_pairs int NOT NULL DEFAULT 0,
			joint_bidders_triples int NOT NULL DEFAULT 0, anomalous_prices int NOT NULL DEFAULT 0,
			contract_fragmentation int NOT NULL DEFAULT 0,
			seasonal_year_end_spike int NOT NULL DEFAULT 0,
			duplicate_plan_costs int NOT NULL DEFAULT 0,
			unit_quantity_anomalies int NOT NULL DEFAULT 0,
			direct_award_concentration int NOT NULL DEFAULT 0,
			repeated_need int NOT NULL DEFAULT 0,
			multi_supplier_fragmentation int NOT NULL DEFAULT 0,
			payment_without_act int NOT NULL DEFAULT 0,
			shared_supplier_contacts int NOT NULL DEFAULT 0,
			anomalous_prepayment int NOT NULL DEFAULT 0,
			total_count int NOT NULL DEFAULT 0,
			updated_at timestamptz
		)`,
		`CREATE TABLE analytics_company_indicator_yearly_counts (
			bin text NOT NULL, year int NOT NULL, contract_sum_increase int NOT NULL DEFAULT 0,
			partnership_intensity int NOT NULL DEFAULT 0, accelerated_payments int NOT NULL DEFAULT 0,
			super_dumping int NOT NULL DEFAULT 0, minimal_dumping int NOT NULL DEFAULT 0,
			joint_bidders int NOT NULL DEFAULT 0, joint_bidders_pairs int NOT NULL DEFAULT 0,
			joint_bidders_triples int NOT NULL DEFAULT 0, anomalous_prices int NOT NULL DEFAULT 0,
			contract_fragmentation int NOT NULL DEFAULT 0, total_count int NOT NULL DEFAULT 0,
			updated_at timestamptz, PRIMARY KEY (bin, year)
		)`,
		`CREATE TABLE analytics_tender_competition (
			exclude_direct_procurement boolean NOT NULL, fin_year int NOT NULL,
			avg_participants numeric(10,4) NOT NULL, total_tenders bigint NOT NULL,
			updated_at timestamptz, UNIQUE (exclude_direct_procurement, fin_year)
		)`,
		`CREATE TABLE analytics_participant_distribution (
			exclude_direct_procurement boolean NOT NULL, participant_count int NOT NULL,
			tender_count bigint NOT NULL, label text NOT NULL, total_tenders bigint NOT NULL,
			updated_at timestamptz, UNIQUE (exclude_direct_procurement, participant_count)
		)`,
		`CREATE TABLE analytics_indicators_by_year (
			indicator text NOT NULL, label text NOT NULL, fin_year int NOT NULL,
			pending_count bigint NOT NULL, updated_at timestamptz, UNIQUE (indicator, fin_year)
		)`,
		`CREATE TABLE analytics_indicators_by_region (
			region_id int NOT NULL, region_name text NOT NULL, indicator text NOT NULL,
			label text NOT NULL, fin_year int NOT NULL, pending_count bigint NOT NULL,
			total_contracts bigint NOT NULL, contracts_10m_count bigint NOT NULL,
			direct_contracts_count bigint NOT NULL, items_100k_count bigint NOT NULL,
			unique_pairs_count bigint NOT NULL, updated_at timestamptz,
			UNIQUE (region_id, indicator, fin_year)
		)`,
		`CREATE TABLE analytics_partnership_by_trade_method (
			trade_method text NOT NULL, trade_method_kk text NOT NULL, fin_year int NOT NULL,
			pair_count bigint NOT NULL, updated_at timestamptz, UNIQUE (trade_method, fin_year)
		)`,
	}
	for _, table := range []string{
		"contract_sum_increase", "accelerated_payments", "super_dumping",
		"minimal_dumping", "anomalous_prices", "contract_fragmentation",
	} {
		statements = append(statements, fmt.Sprintf(`CREATE TABLE indicators.%s (
			customer_bin text NOT NULL, supplier_bin text NOT NULL,
			hidden boolean NOT NULL, year int NOT NULL, region_id int NOT NULL DEFAULT 1)`, table))
	}
	for _, table := range []string{"seasonal_year_end_spike", "duplicate_plan_costs", "unit_quantity_anomalies"} {
		statements = append(statements, fmt.Sprintf(`CREATE TABLE indicators.%s (
			customer_bin text NOT NULL, supplier_bin text NOT NULL,
			hidden boolean NOT NULL, year int NOT NULL,
			region_id int NOT NULL DEFAULT 1)`, table))
	}
	statements = append(statements,
		`CREATE TABLE indicators.direct_award_concentration (id bigint PRIMARY KEY, contract_ids bigint[] NOT NULL, customer_bin text, supplier_bin text, fin_year int, hidden boolean)`,
		`CREATE TABLE indicators.repeated_need (id bigint PRIMARY KEY, contract_ids bigint[] NOT NULL, anchor_contract_id bigint, customer_bin text, year int, hidden boolean)`,
		`CREATE TABLE indicators.multi_supplier_fragmentation (id bigint PRIMARY KEY, contract_ids bigint[] NOT NULL, customer_bin text, region_id int, year int, hidden boolean)`,
		`CREATE TABLE indicators.payment_without_act (id bigint PRIMARY KEY, customer_bin text, supplier_bin text, region_id int, fin_year int, hidden boolean)`,
		`CREATE TABLE indicators.shared_supplier_contacts (id bigint PRIMARY KEY, supplier_bin text, hidden boolean)`,
		`CREATE TABLE indicators.anomalous_prepayment (id bigint PRIMARY KEY, customer_bin text, supplier_bin text, region_id int, fin_year int, hidden boolean)`,
		`CREATE TABLE partnerships.partnership_intensity_years (
			customer_bin text NOT NULL, supplier_bin text NOT NULL,
			hidden boolean NOT NULL, year int NOT NULL, region_id int NOT NULL DEFAULT 1)`,
		`CREATE TABLE partnerships.joint_bidders_2_years (
			participant_bin_1 text NOT NULL, participant_bin_2 text NOT NULL,
			hidden boolean NOT NULL, year int NOT NULL,
			region_id int NOT NULL DEFAULT 1)`,
		`CREATE TABLE partnerships.joint_bidders_3_years (
			participant_bin_1 text NOT NULL, participant_bin_2 text NOT NULL,
			participant_bin_3 text NOT NULL, hidden boolean NOT NULL, year int NOT NULL)`,
		`CREATE VIEW partnerships.joint_bidders_2_active AS SELECT * FROM partnerships.joint_bidders_2_years`,
		`CREATE VIEW partnerships.joint_bidders_3_active AS SELECT * FROM partnerships.joint_bidders_3_years`,
	)

	for _, statement := range statements {
		_, err := pool.Exec(t.Context(), statement)
		require.NoError(t, err, statement)
	}
}

func seedAnalyticsIntegrationData(t testing.TB, pool *pgxpool.Pool) {
	t.Helper()
	ctx := t.Context()
	_, err := pool.Exec(ctx, `INSERT INTO contracts
		(id, fin_year, region_id, customer_bin, supplier_bin, contract_sum, fakt_sum, fakt_trade_name, trd_buy_id)
		SELECT g, 2020 + (g % 3), 1 + (g % 4), 'C' || lpad((g % 100)::text, 3, '0'),
			'S' || lpad((g % 80)::text, 3, '0'),
			CASE WHEN g % 4 = 0 THEN 11000000 ELSE 1000 END,
			CASE WHEN g % 7 = 0 THEN 12000000 ELSE 1000 END,
			CASE WHEN g % 5 = 0 THEN 'direct purchase' ELSE 'competitive' END,
			g
		FROM generate_series(1, 12000) AS g`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO contracts
		(id, fin_year, region_id, customer_bin, supplier_bin, contract_sum, fakt_sum,
		 fakt_trade_name, fakt_trade_name_kk, trd_buy_id, root_id, parent_id)
		VALUES (12001, 2022, 1, 'special', 'partner', 20000000, 1,
			'negotiated', 'келіссөз', 12001, 12001, 0)`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE contracts SET root_id = id WHERE root_id = 0`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO indicators.repeated_need
		(id, contract_ids, anchor_contract_id, customer_bin, year, hidden)
		VALUES (1, ARRAY[12001], 12001, 'special', 2022, false)`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO indicators.multi_supplier_fragmentation
		(id, contract_ids, customer_bin, region_id, year, hidden)
		VALUES (1, ARRAY[12001], 'special', 1, 2022, false)`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO contract_plans
		SELECT id, CASE WHEN id % 2 = 0 THEN 150000 ELSE 10 END FROM contracts`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO tender_participants
		SELECT trd_buy_id, supplier_bin FROM contracts
		UNION ALL SELECT trd_buy_id, 'extra-' || supplier_bin FROM contracts WHERE id % 3 = 0`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO regions SELECT g, ARRAY['Region ' || g::text] FROM generate_series(1, 4) AS g`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO indicators.anomalous_prices
		(customer_bin, supplier_bin, hidden, year)
		SELECT 'C' || lpad((g % 100)::text, 3, '0'), 'S' || lpad((g % 80)::text, 3, '0'),
			false, 2020 + (g % 3) FROM generate_series(1, 20000) AS g`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO indicators.contract_sum_increase
		(customer_bin, supplier_bin, hidden, year) VALUES
		('special', 'supplier', false, 2021), ('published', 'published-s', false, 2021),
		('hidden', 'hidden-s', true, 2021)`)
	require.NoError(t, err)
	for _, table := range []string{"accelerated_payments", "super_dumping", "minimal_dumping", "contract_fragmentation"} {
		_, err = pool.Exec(ctx, fmt.Sprintf(`INSERT INTO indicators.%s
			(customer_bin, supplier_bin, hidden, year, region_id)
			VALUES ('special', '%s-supplier', false, 2022, 1)`, table, table))
		require.NoError(t, err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO indicators.anomalous_prices
		(customer_bin, supplier_bin, hidden, year, region_id)
		VALUES ('special', 'anomalous-supplier', false, 2022, 1)`)
	require.NoError(t, err)
	for _, table := range []string{"seasonal_year_end_spike", "duplicate_plan_costs", "unit_quantity_anomalies"} {
		_, err = pool.Exec(ctx, fmt.Sprintf(`INSERT INTO indicators.%s
			(customer_bin, supplier_bin, hidden, year, region_id)
			VALUES ('special', '%s-supplier', false, 2022, 1)`, table, table))
		require.NoError(t, err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO partnerships.partnership_intensity_years
		(customer_bin, supplier_bin, hidden, year) VALUES ('special', 'partner', false, 2022)`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO partnerships.joint_bidders_2_years
		(participant_bin_1, participant_bin_2, hidden, year) VALUES ('special', 'bidder', false, 2022)`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO partnerships.joint_bidders_3_years VALUES
		('special', 'triple-2', 'triple-3', false, 2022)`)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `INSERT INTO analytics_market_stats VALUES
		(1999, 1, 1, 1, 1, 1, 1, 1, now()), (2020, 0, 0, 0, 0, 0, 0, 0, now())`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO analytics_regional_trends VALUES
		(99, 1999, 1, 1, 1, 1, 1, now())`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO analytics_company_indicator_counts (bin, total_count) VALUES ('stale', 1)`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO analytics_company_indicator_yearly_counts (bin, year, total_count) VALUES ('stale', 1999, 1)`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO analytics_tender_competition VALUES (false, 1999, 1, 1, now())`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO analytics_participant_distribution VALUES (false, 99, 1, 'stale', 1, now())`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO analytics_indicators_by_year VALUES ('stale', 'stale', 1999, 1, now())`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO analytics_indicators_by_region VALUES
		(99, 'stale', 'stale', 'stale', 1999, 1, 1, 1, 1, 1, 1, now())`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO analytics_partnership_by_trade_method VALUES ('stale', '', 1999, 1, now())`)
	require.NoError(t, err)
}

func assertProjectionParityAndStaleDeletion(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := t.Context()
	var marketRows, sourceYears int
	require.NoError(t, pool.QueryRow(ctx, `SELECT COUNT(*) FROM analytics_market_stats`).Scan(&marketRows))
	require.NoError(t, pool.QueryRow(ctx, `SELECT COUNT(DISTINCT fin_year) FROM contracts WHERE fin_year BETWEEN 2020 AND 2022`).Scan(&sourceYears))
	assert.Equal(t, sourceYears, marketRows)

	var mismatches int
	require.NoError(t, pool.QueryRow(ctx, `SELECT COUNT(*) FROM analytics_market_stats a
		JOIN (SELECT fin_year, COUNT(*) contract_count, COUNT(DISTINCT supplier_bin) unique_suppliers,
			COUNT(DISTINCT customer_bin) unique_customers FROM contracts GROUP BY fin_year) expected USING (fin_year)
		WHERE (a.contract_count, a.unique_suppliers, a.unique_customers)
			IS DISTINCT FROM (expected.contract_count, expected.unique_suppliers, expected.unique_customers)`).Scan(&mismatches))
	assert.Zero(t, mismatches)

	for _, query := range []string{
		`SELECT COUNT(*) FROM analytics_market_stats WHERE fin_year = 1999`,
		`SELECT COUNT(*) FROM analytics_regional_trends WHERE region_id = 99`,
		`SELECT COUNT(*) FROM analytics_company_indicator_counts WHERE bin = 'stale'`,
		`SELECT COUNT(*) FROM analytics_company_indicator_yearly_counts WHERE bin = 'stale'`,
		`SELECT COUNT(*) FROM analytics_tender_competition WHERE fin_year = 1999`,
		`SELECT COUNT(*) FROM analytics_participant_distribution WHERE participant_count = 99`,
		`SELECT COUNT(*) FROM analytics_indicators_by_year WHERE indicator = 'stale'`,
		`SELECT COUNT(*) FROM analytics_indicators_by_region WHERE indicator = 'stale'`,
		`SELECT COUNT(*) FROM analytics_partnership_by_trade_method WHERE trade_method = 'stale'`,
	} {
		var count int
		require.NoError(t, pool.QueryRow(ctx, query).Scan(&count))
		assert.Zero(t, count)
	}

	var specialTotal, specialYearTotal int
	require.NoError(t, pool.QueryRow(ctx, `SELECT total_count FROM analytics_company_indicator_counts WHERE bin = 'special'`).Scan(&specialTotal))
	require.NoError(t, pool.QueryRow(ctx, `SELECT SUM(total_count) FROM analytics_company_indicator_yearly_counts WHERE bin = 'special'`).Scan(&specialYearTotal))
	assert.Equal(t, 14, specialTotal)
	assert.Equal(t, 9, specialYearTotal)
	var supplierRepeated, supplierFragmentation int
	require.NoError(t, pool.QueryRow(ctx, `SELECT repeated_need, multi_supplier_fragmentation
		FROM analytics_company_indicator_counts WHERE bin = 'partner'`).Scan(&supplierRepeated, &supplierFragmentation))
	assert.Equal(t, 1, supplierRepeated)
	assert.Equal(t, 1, supplierFragmentation)

	expectedFingerprints := map[string]string{
		"analytics_market_stats":                    "ee82d5156deaa1eb1528c28e745efca5",
		"analytics_regional_trends":                 "f2325dfa571ed31ddd42683c081e9f58",
		"analytics_tender_competition":              "b287a099890e98d9ebba338a4ab6eac2",
		"analytics_participant_distribution":        "999c3f4638e72b56227d4f09899731ec",
		"analytics_partnership_by_trade_method":     "202a54c45fd7cd4cf39166ec2328f999",
		"analytics_company_indicator_yearly_counts": "a8f8644b6256dc7e379fe2013546f1e0",
	}
	for table, expected := range expectedFingerprints {
		var nullTimestamps int
		require.NoError(t, pool.QueryRow(ctx, "SELECT COUNT(*) FROM "+table+" WHERE updated_at IS NULL").Scan(&nullTimestamps))
		assert.Zero(t, nullTimestamps, table+" must project updated_at")
		assert.Equal(t, expected, projectionFingerprint(t, pool, table), table+" all-column projection mismatch")
	}
}

func assertCompanyRoleExpansionParity(t *testing.T, pool *pgxpool.Pool, queries *db.Queries) {
	t.Helper()
	ctx := t.Context()
	beforeCounts := projectionTableState(t, pool, "analytics_company_indicator_counts")
	beforeYearly := projectionTableState(t, pool, "analytics_company_indicator_yearly_counts")

	_, err := pool.Exec(ctx, `INSERT INTO indicators.contract_sum_increase
		(customer_bin, supplier_bin, hidden, year) VALUES ('', '', false, 2022)`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO partnerships.joint_bidders_2_years
		(participant_bin_1, participant_bin_2, hidden, year)
		VALUES ('same-pair', 'same-pair', false, 2022)`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO partnerships.joint_bidders_3_years
		(participant_bin_1, participant_bin_2, participant_bin_3, hidden, year)
		VALUES ('same-triple', 'same-triple', 'same-triple', false, 2022)`)
	require.NoError(t, err)
	require.NoError(t, queries.RefreshAnalyticsCompanyIndicatorCounts(ctx))
	require.NoError(t, queries.RefreshAnalyticsCompanyIndicatorYearlyCounts(ctx))

	for _, check := range []struct {
		table       string
		bin         string
		where       string
		expressions string
		expected    []int
	}{
		{"analytics_company_indicator_counts", "", "bin = $1", "contract_sum_increase, total_count", []int{2, 2}},
		{"analytics_company_indicator_yearly_counts", "", "bin = $1 AND year = 2022", "contract_sum_increase, total_count", []int{2, 2}},
		{"analytics_company_indicator_counts", "same-pair", "bin = $1", "joint_bidders, joint_bidders_pairs, joint_bidders_triples, total_count", []int{2, 2, 0, 2}},
		{"analytics_company_indicator_yearly_counts", "same-pair", "bin = $1 AND year = 2022", "joint_bidders, joint_bidders_pairs, joint_bidders_triples, total_count", []int{2, 2, 0, 2}},
		{"analytics_company_indicator_counts", "same-triple", "bin = $1", "joint_bidders, joint_bidders_pairs, joint_bidders_triples, total_count", []int{3, 0, 3, 3}},
		{"analytics_company_indicator_yearly_counts", "same-triple", "bin = $1 AND year = 2022", "joint_bidders, joint_bidders_pairs, joint_bidders_triples, total_count", []int{3, 0, 3, 3}},
	} {
		values := make([]int, len(check.expected))
		destinations := make([]any, len(values))
		for index := range values {
			destinations[index] = &values[index]
		}
		require.NoError(t, pool.QueryRow(ctx, "SELECT "+check.expressions+" FROM "+check.table+" WHERE "+check.where, check.bin).Scan(destinations...))
		assert.Equal(t, check.expected, values, check.table+" role multiplicity mismatch for "+check.bin)
	}

	_, err = pool.Exec(ctx, `ALTER TABLE indicators.contract_sum_increase ALTER COLUMN supplier_bin DROP NOT NULL`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO indicators.contract_sum_increase
		(customer_bin, supplier_bin, hidden, year) VALUES ('null-peer', NULL, false, 2022)`)
	require.NoError(t, err)
	countsWithEdges := projectionTableState(t, pool, "analytics_company_indicator_counts")
	yearlyWithEdges := projectionTableState(t, pool, "analytics_company_indicator_yearly_counts")
	err = queries.RefreshAnalyticsCompanyIndicatorCounts(ctx)
	require.ErrorContains(t, err, `null value in column "bin"`)
	assert.Equal(t, countsWithEdges, projectionTableState(t, pool, "analytics_company_indicator_counts"))
	err = queries.RefreshAnalyticsCompanyIndicatorYearlyCounts(ctx)
	require.ErrorContains(t, err, `null value in column "bin"`)
	assert.Equal(t, yearlyWithEdges, projectionTableState(t, pool, "analytics_company_indicator_yearly_counts"))

	_, err = pool.Exec(ctx, `DELETE FROM indicators.contract_sum_increase
		WHERE (customer_bin = '' AND supplier_bin = '') OR customer_bin = 'null-peer'`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `ALTER TABLE indicators.contract_sum_increase ALTER COLUMN supplier_bin SET NOT NULL`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `DELETE FROM partnerships.joint_bidders_2_years
		WHERE participant_bin_1 = 'same-pair' AND participant_bin_2 = 'same-pair'`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `DELETE FROM partnerships.joint_bidders_3_years
		WHERE participant_bin_1 = 'same-triple' AND participant_bin_2 = 'same-triple' AND participant_bin_3 = 'same-triple'`)
	require.NoError(t, err)
	require.NoError(t, queries.RefreshAnalyticsCompanyIndicatorCounts(ctx))
	require.NoError(t, queries.RefreshAnalyticsCompanyIndicatorYearlyCounts(ctx))
	assert.Equal(t, beforeCounts, projectionTableState(t, pool, "analytics_company_indicator_counts"))
	assert.Equal(t, beforeYearly, projectionTableState(t, pool, "analytics_company_indicator_yearly_counts"))
}

var analyticsProjectionTables = []string{
	"analytics_market_stats", "analytics_regional_trends", "analytics_tender_competition",
	"analytics_participant_distribution", "analytics_indicators_by_year",
	"analytics_indicators_by_region", "analytics_partnership_by_trade_method",
	"analytics_company_indicator_counts", "analytics_company_indicator_yearly_counts",
}

func projectionTupleVersions(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	parts := make([]string, 0, len(analyticsProjectionTables))
	for _, table := range analyticsProjectionTables {
		parts = append(parts, projectionTableState(t, pool, table))
	}
	return strings.Join(parts, "|")
}

func projectionTableState(t *testing.T, pool *pgxpool.Pool, table string) string {
	t.Helper()
	var state string
	err := pool.QueryRow(t.Context(), fmt.Sprintf(
		`SELECT COALESCE(string_agg(xmin::text || ':' || ctid::text || ':' || to_jsonb(row_value)::text,
			',' ORDER BY (to_jsonb(row_value) - 'updated_at')::text), '') FROM %s AS row_value`, table,
	)).Scan(&state)
	require.NoError(t, err)
	return state
}

func projectionFingerprint(t *testing.T, pool *pgxpool.Pool, table string) string {
	t.Helper()
	var fingerprint string
	err := pool.QueryRow(t.Context(), fmt.Sprintf(
		`SELECT md5(COALESCE(string_agg((to_jsonb(row_value) - 'updated_at')::text,
			',' ORDER BY (to_jsonb(row_value) - 'updated_at')::text), '')) FROM %s AS row_value`, table,
	)).Scan(&fingerprint)
	require.NoError(t, err)
	return fingerprint
}

type explainPlanExpectation struct {
	query            string
	maxSourceScans   map[string]int
	exactSourceScans bool
}

func assertPlainExplainPlans(t *testing.T, pool *pgxpool.Pool, tracer *refreshQueryTracer) {
	t.Helper()
	before := projectionTupleVersions(t, pool)
	expectations := []explainPlanExpectation{
		{"RefreshAnalyticsMarketStats", map[string]int{"contracts": 2, "contract_plans": 1}, false},
		{"RefreshAnalyticsRegionalTrends", map[string]int{"contracts": 2, "contract_plans": 1}, false},
		{"RefreshAnalyticsTenderCompetition", map[string]int{"contracts": 1, "tender_participants": 1}, false},
		{"RefreshAnalyticsParticipantDistribution", map[string]int{"contracts": 1, "tender_participants": 1}, false},
		{"RefreshAnalyticsIndicatorsByYear", indicatorSourceScanBudgets(1), false},
		{"RefreshAnalyticsIndicatorsByRegion", mergeScanBudgets(indicatorSourceScanBudgets(1), map[string]int{"regions": 1, "analytics_regional_trends": 1}), false},
		{"RefreshAnalyticsPartnershipByTradeMethod", map[string]int{"contracts": 1, "partnership_intensity_years": 1}, false},
		{"RefreshAnalyticsCompanyIndicatorCounts", indicatorCompanyScanBudgets(), true},
		{"RefreshAnalyticsCompanyIndicatorYearlyCounts", indicatorCompanyScanBudgets(), true},
	}
	for _, expectation := range expectations {
		t.Run(expectation.query, func(t *testing.T) {
			query, ok := tracer.query(expectation.query)
			require.True(t, ok, "refresh query was not captured")
			plan := explainJSON(t, pool, "EXPLAIN (COSTS, VERBOSE, SETTINGS, FORMAT JSON) "+query.sql, query.args...)
			cteScans, relationScans, tempBlocks := summarizePlan(plan)
			assert.GreaterOrEqual(t, cteScans["desired"], 2, "desired rows must be materialized and reused by publication DML")
			assert.Zero(t, tempBlocks, "plain EXPLAIN must remain production-safe and never execute the statement")
			for relation, maxScans := range expectation.maxSourceScans {
				scans := relationScans[relation]
				if expectation.exactSourceScans {
					assert.Equal(t, maxScans, scans, "%s must have exactly one scan node", relation)
				} else {
					assert.LessOrEqual(t, scans, maxScans, "%s is scanned more often than its intentional aggregation branches", relation)
				}
			}
		})
	}
	assert.Equal(t, before, projectionTupleVersions(t, pool), "plain EXPLAIN must not execute refresh DML")
}

func (tracer *refreshQueryTracer) query(name string) (capturedQuery, bool) {
	tracer.mu.Lock()
	defer tracer.mu.Unlock()
	query, ok := tracer.queries[name]
	return query, ok
}

func explainJSON(t testing.TB, querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, sql string, args ...any) map[string]any {
	t.Helper()
	var raw []byte
	require.NoError(t, querier.QueryRow(t.Context(), sql, args...).Scan(&raw))
	var documents []map[string]any
	require.NoError(t, json.Unmarshal(raw, &documents))
	require.Len(t, documents, 1)
	plan, ok := documents[0]["Plan"].(map[string]any)
	require.True(t, ok)
	return plan
}

func summarizePlan(plan map[string]any) (map[string]int, map[string]int, int64) {
	cteScans := make(map[string]int)
	relationScans := make(map[string]int)
	var tempBlocks int64
	var visit func(map[string]any)
	visit = func(node map[string]any) {
		if node["Node Type"] == "CTE Scan" {
			if name, ok := node["CTE Name"].(string); ok {
				cteScans[name]++
			}
		}
		if relation, ok := node["Relation Name"].(string); ok {
			relationScans[relation]++
		}
		for _, key := range []string{"Temp Read Blocks", "Temp Written Blocks"} {
			if blocks, ok := node[key].(float64); ok {
				tempBlocks += int64(blocks)
			}
		}
		if children, hasChildren := node["Plans"].([]any); hasChildren {
			for _, child := range children {
				if childPlan, isPlan := child.(map[string]any); isPlan {
					visit(childPlan)
				}
			}
		}
	}
	visit(plan)
	return cteScans, relationScans, tempBlocks
}

func indicatorSourceScanBudgets(scans int) map[string]int {
	budgets := make(map[string]int)
	for _, table := range []string{
		"contract_sum_increase", "super_dumping", "minimal_dumping", "accelerated_payments",
		"anomalous_prices", "contract_fragmentation", "partnership_intensity_years",
		"joint_bidders_2_years", "seasonal_year_end_spike", "duplicate_plan_costs", "unit_quantity_anomalies",
	} {
		budgets[table] = scans
	}
	return budgets
}

func indicatorCompanyScanBudgets() map[string]int {
	budgets := indicatorSourceScanBudgets(1)
	delete(budgets, "seasonal_year_end_spike")
	delete(budgets, "duplicate_plan_costs")
	delete(budgets, "unit_quantity_anomalies")
	budgets["joint_bidders_3_years"] = 1
	return budgets
}

func mergeScanBudgets(left, right map[string]int) map[string]int {
	maps.Copy(left, right)
	return left
}

func seedAnalyticsBenchmarkData(t testing.TB, pool *pgxpool.Pool) {
	t.Helper()
	seedAnalyticsIntegrationData(t, pool)
	ctx := t.Context()
	_, err := pool.Exec(ctx, `INSERT INTO contracts
		(id, fin_year, region_id, customer_bin, supplier_bin, contract_sum, fakt_sum, fakt_trade_name, trd_buy_id)
		SELECT g, 2020 + (g % 3), 1 + (g % 4), 'C' || lpad((g % 10000)::text, 5, '0'),
			'S' || lpad((g % 8000)::text, 5, '0'), CASE WHEN g % 4 = 0 THEN 11000000 ELSE 1000 END,
			CASE WHEN g % 7 = 0 THEN 12000000 ELSE 1000 END,
			CASE WHEN g % 5 = 0 THEN 'direct purchase' ELSE 'competitive' END, g
		FROM generate_series(12002, 120000) AS g`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO contract_plans
		SELECT id, CASE WHEN id % 2 = 0 THEN 150000 ELSE 10 END FROM contracts WHERE id > 12001`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO tender_participants
		SELECT trd_buy_id, supplier_bin FROM contracts WHERE id > 12001
		UNION ALL SELECT trd_buy_id, 'extra-' || supplier_bin FROM contracts WHERE id > 12001 AND id % 3 = 0`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO indicators.anomalous_prices
		SELECT 'C' || lpad((g % 10000)::text, 5, '0'), 'S' || lpad((g % 8000)::text, 5, '0'),
			1, false, 2020 + (g % 3) FROM generate_series(20001, 200000) AS g`)
	require.NoError(t, err)
	for _, table := range []string{
		"contract_sum_increase", "accelerated_payments", "super_dumping",
		"minimal_dumping", "contract_fragmentation",
	} {
		_, err = pool.Exec(ctx, fmt.Sprintf(`INSERT INTO indicators.%s
			SELECT 'BC' || lpad((g %% 10000)::text, 5, '0'), 'BS' || lpad((g %% 8000)::text, 5, '0'),
				1, false, 2020 + (g %% 3), 1 FROM generate_series(2, 50000) AS g`, table))
		require.NoError(t, err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO partnerships.partnership_intensity_years
		SELECT 'PC' || lpad((g % 10000)::text, 5, '0'), 'PS' || lpad((g % 8000)::text, 5, '0'),
			1, false, 2020 + (g % 3), 1 FROM generate_series(2, 50000) AS g`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO partnerships.joint_bidders_2_years
		SELECT 'P2A' || lpad((g % 10000)::text, 5, '0'), 'P2B' || lpad((g % 8000)::text, 5, '0'),
			1, false, 2020 + (g % 3), 1 FROM generate_series(2, 50000) AS g`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO partnerships.joint_bidders_3_years
		SELECT 'P3A' || lpad((g % 10000)::text, 5, '0'), 'P3B' || lpad((g % 8000)::text, 5, '0'),
			'P3C' || lpad((g % 6000)::text, 5, '0'), 1, false, 2020 + (g % 3)
		FROM generate_series(2, 50000) AS g`)
	require.NoError(t, err)
	for _, statement := range []string{
		`CREATE INDEX ON contracts (fin_year)`, `CREATE INDEX ON contracts (region_id, fin_year)`,
		`CREATE INDEX ON contract_plans (contract_id)`, `CREATE INDEX ON tender_participants (trd_buy_id)`,
		`ANALYZE`,
	} {
		_, err = pool.Exec(ctx, statement)
		require.NoError(t, err)
	}
}

func BenchmarkAnalyticsDifferentialRefresh_PostgreSQL(b *testing.B) {
	pool, tracer := newAnalyticsIntegrationDatabase(b)
	createAnalyticsIntegrationSchema(b, pool)
	seedAnalyticsBenchmarkData(b, pool)
	params := newAnalyticsRefreshParams()
	queries := db.New(pool)
	require.NoError(b, refreshAllAnalytics(b.Context(), queries, params))

	tracer.mu.Lock()
	captured := make(map[string]capturedQuery, len(tracer.queries))
	maps.Copy(captured, tracer.queries)
	tracer.mu.Unlock()
	require.Len(b, captured, 9)
	for name, query := range captured {
		tx, err := pool.Begin(b.Context())
		require.NoError(b, err)
		_, err = tx.Exec(b.Context(), "SET LOCAL work_mem = '256MB'")
		require.NoError(b, err)
		_, err = tx.Exec(b.Context(), "SET LOCAL jit = off")
		require.NoError(b, err)
		plan := explainJSON(b, tx, "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+query.sql, query.args...)
		_, relationScans, tempBlocks := summarizePlan(plan)
		require.Zero(b, tempBlocks, "production-shaped refresh spilled temporary blocks")
		if name == "RefreshAnalyticsCompanyIndicatorCounts" || name == "RefreshAnalyticsCompanyIndicatorYearlyCounts" {
			for relation := range indicatorCompanyScanBudgets() {
				require.Equal(b, 1, relationScans[relation], "%s production-shaped plan must scan %s exactly once", name, relation)
			}
		}
		require.NoError(b, tx.Rollback(b.Context()))
	}

	b.ResetTimer()
	for range b.N {
		require.NoError(b, refreshAllAnalytics(b.Context(), queries, params))
	}
}
