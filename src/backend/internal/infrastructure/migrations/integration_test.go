package migrations

import (
	"context"
	"database/sql"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const baselineVersion = int64(20260723120000)

func TestBaselineMigrationOnPostgres18(t *testing.T) {
	database, ctx := openMigrationDatabase(t)
	resetMigrationDatabase(t, ctx, database)

	provider := newProvider(t, database, os.DirFS("../../../migrations"))
	results, err := provider.UpTo(ctx, baselineVersion)
	if err != nil {
		t.Fatalf("apply baseline: %v", err)
	}
	if len(results) != 1 || results[0].Source.Version != baselineVersion {
		t.Fatalf("applied migrations = %+v, want baseline %d", results, baselineVersion)
	}
	assertBaselineState(t, ctx, database)

	results, err = provider.Up(ctx)
	if err != nil {
		t.Fatalf("run migrator at head: %v", err)
	}
	sources := provider.ListSources()
	if len(results) != len(sources)-1 {
		t.Fatalf("applied %d migrations after baseline, want %d", len(results), len(sources)-1)
	}
	for index, result := range results {
		if result.Source.Version != sources[index+1].Version {
			t.Fatalf("applied migration %d, want %d", result.Source.Version, sources[index+1].Version)
		}
	}
	assertAnalystWorkflowRemoved(t, ctx, database)
	results, err = provider.Up(ctx)
	if err != nil {
		t.Fatalf("rerun migrator at head: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("migrator rerun at head applied %d migrations, want zero", len(results))
	}
}

func assertAnalystWorkflowRemoved(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()

	var removedTables, removedColumns, hiddenColumns, staticWeightColumns int
	var scoresPreserved, operationalStatePreserved, activeViewsReadOnly, recoveryReadOnly bool
	if err := database.QueryRowContext(ctx, `
		SELECT
			(SELECT count(*) FROM unnest(ARRAY[
				'public.indicator_events',
				'public.indicator_feedback',
				'public.indicator_weight_history',
				'public.job_failures',
				'public.suspicious_contract_verdict_history',
				'public.suspicious_contract_verdicts',
				'public.e2e_indicator_rollback_journal',
				'public.e2e_suspicious_rollback_journal',
				'partnerships.joint_bidders_2_workflow',
				'partnerships.joint_bidders_3_workflow',
				'partnerships.joint_bidders_event_arity_backfill_report'
			]::text[]) relation_name WHERE to_regclass(relation_name) IS NULL),
			(SELECT count(*)
			 FROM information_schema.columns
			 WHERE table_schema IN ('indicators', 'partnerships')
			   AND column_name IN ('status', 'reason', 'assigned_to', 'assigned_at')
			   AND table_name IN (
				'accelerated_payments', 'anomalous_prices', 'contract_fragmentation',
				'contract_sum_increase', 'duplicate_plan_costs', 'minimal_dumping',
				'seasonal_year_end_spike', 'super_dumping', 'unit_quantity_anomalies',
				'joint_bidders_4_years', 'partnership_intensity_years'
			   )),
			(SELECT count(*)
			 FROM information_schema.columns
			 WHERE table_schema IN ('indicators', 'partnerships')
			   AND column_name = 'hidden'
			   AND table_name IN (
				'accelerated_payments', 'anomalous_prices', 'contract_fragmentation',
				'contract_sum_increase', 'duplicate_plan_costs', 'minimal_dumping',
				'seasonal_year_end_spike', 'super_dumping', 'unit_quantity_anomalies',
				'joint_bidders_4_years', 'partnership_intensity_years'
			   )),
			(SELECT count(*) FROM information_schema.columns
			 WHERE table_schema = 'public' AND table_name = 'indicator_weights'
			   AND column_name IN ('indicator_id', 'base_weight', 'learned_weight', 'precision', 'updated_at')),
			to_regclass('public.suspicious_contract_scores') IS NOT NULL
				AND to_regclass('public.suspicious_contract_score_history') IS NOT NULL,
			to_regclass('public.scheduled_runs') IS NOT NULL
				AND to_regclass('public.unload_requests') IS NOT NULL
				AND to_regclass('partnerships.joint_bidders_recalculation_runs') IS NOT NULL,
			position('workflow' in pg_get_viewdef('partnerships.joint_bidders_2_active'::regclass)) = 0
				AND position('status' in pg_get_viewdef('partnerships.joint_bidders_2_active'::regclass)) = 0
				AND position('workflow' in pg_get_viewdef('partnerships.joint_bidders_3_active'::regclass)) = 0
				AND position('status' in pg_get_viewdef('partnerships.joint_bidders_3_active'::regclass)) = 0,
			position('indicator_events' in pg_get_functiondef('public.complete_e2e_run_recovery(uuid,integer)'::regprocedure)) = 0
				AND position('verdict' in pg_get_functiondef('public.complete_e2e_run_recovery(uuid,integer)'::regprocedure)) = 0
	`).Scan(
		&removedTables,
		&removedColumns,
		&hiddenColumns,
		&staticWeightColumns,
		&scoresPreserved,
		&operationalStatePreserved,
		&activeViewsReadOnly,
		&recoveryReadOnly,
	); err != nil {
		t.Fatalf("inspect read-only schema: %v", err)
	}
	if removedTables != 11 || removedColumns != 0 || hiddenColumns != 11 || staticWeightColumns != 5 ||
		!scoresPreserved || !operationalStatePreserved || !activeViewsReadOnly || !recoveryReadOnly {
		t.Fatalf(
			"read-only schema tables=%d columns=%d hidden=%d weights=%d scores=%t operational=%t views=%t recovery=%t",
			removedTables, removedColumns, hiddenColumns, staticWeightColumns,
			scoresPreserved, operationalStatePreserved, activeViewsReadOnly, recoveryReadOnly,
		)
	}
	var passwordHashColumns, learningColumns int
	if err := database.QueryRowContext(ctx, `
		SELECT
			(SELECT count(*) FROM information_schema.columns
			 WHERE table_schema = 'public' AND table_name = 'e2e_test_credentials'
			   AND column_name = 'password_hash'),
			(SELECT count(*) FROM information_schema.columns
			 WHERE table_schema = 'public' AND table_name = 'indicator_weights'
			   AND column_name IN ('previous_learned_weight', 'feedback_count', 'phase'))
	`).Scan(&passwordHashColumns, &learningColumns); err != nil {
		t.Fatalf("inspect retired credential and learning columns: %v", err)
	}
	if passwordHashColumns != 0 || learningColumns != 0 {
		t.Fatalf("retired password/learning columns=%d/%d, want 0/0", passwordHashColumns, learningColumns)
	}
	var pgCronExtensions int
	if err := database.QueryRowContext(ctx,
		`SELECT count(*) FROM pg_extension WHERE extname = 'pg_cron'`,
	).Scan(&pgCronExtensions); err != nil {
		t.Fatalf("inspect pg_cron extension: %v", err)
	}
	if pgCronExtensions != 0 {
		t.Fatalf("pg_cron extensions=%d, want 0", pgCronExtensions)
	}
	var protectedIndicatorFlags int
	if err := database.QueryRowContext(ctx, `
		SELECT count(*) FROM indicator_access_flags
		WHERE indicator = ANY(ARRAY[
			'seasonal_year_end_spike', 'duplicate_plan_costs', 'unit_quantity_anomalies',
			'direct_award_concentration', 'repeated_need', 'multi_supplier_fragmentation',
			'payment_without_act', 'shared_supplier_contacts', 'anomalous_prepayment'
		]) AND enabled AND allowed_role_ids = ARRAY[2]::int[]
	`).Scan(&protectedIndicatorFlags); err != nil {
		t.Fatalf("inspect protected indicator access flags: %v", err)
	}
	if protectedIndicatorFlags != 9 {
		t.Fatalf("protected indicator access flags=%d, want 9", protectedIndicatorFlags)
	}
	var responseCacheTables int
	if err := database.QueryRowContext(ctx, `
		SELECT count(*) FROM information_schema.tables
		WHERE table_schema = 'public' AND table_name = 'indicator_response_cache'
	`).Scan(&responseCacheTables); err != nil {
		t.Fatalf("inspect indicator response cache table: %v", err)
	}
	if responseCacheTables != 0 {
		t.Fatalf("indicator response cache tables=%d, want 0", responseCacheTables)
	}
}

func TestFutureMigrationAfterBaseline(t *testing.T) {
	database, ctx := openMigrationDatabase(t)
	resetMigrationDatabase(t, ctx, database)

	provider := newProvider(t, database, os.DirFS("../../../migrations"))
	if _, err := provider.UpTo(ctx, baselineVersion); err != nil {
		t.Fatalf("apply baseline: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("apply released migrations: %v", err)
	}

	futureDir := t.TempDir()
	if err := os.CopyFS(futureDir, os.DirFS("../../../migrations")); err != nil {
		t.Fatalf("copy released migrations: %v", err)
	}
	sources := provider.ListSources()
	futureVersion := sources[len(sources)-1].Version + 1
	const future = `-- +goose Up
CREATE TABLE public.baseline_future_compatibility(id BIGINT PRIMARY KEY);
-- +goose Down
DROP TABLE public.baseline_future_compatibility;
`
	futureName := strconv.FormatInt(futureVersion, 10) + "_future.sql"
	if err := os.WriteFile(filepath.Join(futureDir, futureName), []byte(future), 0o600); err != nil {
		t.Fatalf("write future migration fixture: %v", err)
	}
	futureProvider := newProvider(t, database, os.DirFS(futureDir))
	results, err := futureProvider.Up(ctx)
	if err != nil {
		t.Fatalf("apply future migration: %v", err)
	}
	if len(results) != 1 || results[0].Source.Version != futureVersion {
		t.Fatalf("future migration results = %+v, want only %d", results, futureVersion)
	}
}

func TestBaselineRejectsStaleAndNonemptyDatabases(t *testing.T) {
	t.Run("stale version", func(t *testing.T) {
		database, ctx := openMigrationDatabase(t)
		resetMigrationDatabase(t, ctx, database)
		provider := newProvider(t, database, os.DirFS("../../../migrations"))
		if _, err := database.ExecContext(ctx, `
			CREATE TABLE public.goose_db_version(
				id INTEGER GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
				version_id BIGINT NOT NULL,
				is_applied BOOLEAN NOT NULL,
				tstamp TIMESTAMP NOT NULL DEFAULT NOW()
			);
			INSERT INTO public.goose_db_version(version_id,is_applied)
			VALUES(0,true),(20260716131000,true)
		`); err != nil {
			t.Fatalf("seed stale migration version: %v", err)
		}
		if _, err := provider.Up(ctx); err == nil || !strings.Contains(err.Error(), "fresh database") {
			t.Fatalf("stale database error = %v, want fresh-database guard", err)
		}
		assertNoApplicationSchemas(t, ctx, database)
	})

	t.Run("unversioned nonempty", func(t *testing.T) {
		database, ctx := openMigrationDatabase(t)
		resetMigrationDatabase(t, ctx, database)
		if _, err := database.ExecContext(ctx, `CREATE TABLE public.unversioned_data(id BIGINT)`); err != nil {
			t.Fatalf("seed unversioned table: %v", err)
		}
		provider := newProvider(t, database, os.DirFS("../../../migrations"))
		if _, err := provider.Up(ctx); err == nil || !strings.Contains(err.Error(), "nonempty database") {
			t.Fatalf("nonempty database error = %v, want nonempty guard", err)
		}
		assertNoApplicationSchemas(t, ctx, database)
		var exists bool
		if err := database.QueryRowContext(ctx, `SELECT to_regclass('public.unversioned_data') IS NOT NULL`).Scan(&exists); err != nil {
			t.Fatalf("inspect retained unversioned table: %v", err)
		}
		if !exists {
			t.Fatal("failed baseline changed pre-existing unversioned data")
		}
	})

	t.Run("observer privileged membership", func(t *testing.T) {
		database, ctx := openMigrationDatabase(t)
		resetMigrationDatabase(t, ctx, database)
		if _, err := database.ExecContext(ctx, `
			CREATE ROLE adalqarau_observer_privileged_fixture
				NOLOGIN NOSUPERUSER CREATEDB CREATEROLE NOINHERIT NOREPLICATION BYPASSRLS;
			CREATE ROLE adalqarau_pg_observer
				NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS;
			GRANT adalqarau_observer_privileged_fixture TO adalqarau_pg_observer WITH SET TRUE;
		`); err != nil {
			t.Fatalf("seed privileged observer membership: %v", err)
		}
		t.Cleanup(func() {
			_, _ = database.ExecContext(context.Background(), `
				DROP ROLE IF EXISTS adalqarau_pg_observer;
				DROP ROLE IF EXISTS adalqarau_observer_privileged_fixture;
			`)
		})

		provider := newProvider(t, database, os.DirFS("../../../migrations"))
		if _, err := provider.Up(ctx); err == nil || !strings.Contains(err.Error(), "can SET ROLE to unrelated role") {
			t.Fatalf("privileged observer membership error = %v, want SET ROLE guard", err)
		}
		assertNoApplicationSchemas(t, ctx, database)

		var retained bool
		if err := database.QueryRowContext(ctx, `
			SELECT membership.set_option
			FROM pg_catalog.pg_auth_members membership
			INNER JOIN pg_catalog.pg_roles member_role ON member_role.oid = membership.member
			INNER JOIN pg_catalog.pg_roles granted_role ON granted_role.oid = membership.roleid
			WHERE member_role.rolname = 'adalqarau_pg_observer'
			  AND granted_role.rolname = 'adalqarau_observer_privileged_fixture'
		`).Scan(&retained); err != nil {
			t.Fatalf("inspect retained observer membership: %v", err)
		}
		if !retained {
			t.Fatal("failed baseline changed pre-existing observer membership")
		}
	})
}

func TestBaselineFailureRollsBackAtomically(t *testing.T) {
	database, ctx := openMigrationDatabase(t)
	resetMigrationDatabase(t, ctx, database)

	baseline, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", "20260723120000_baseline.sql"))
	if err != nil {
		t.Fatalf("read baseline: %v", err)
	}
	const marker = "REFRESH MATERIALIZED VIEW public.mv_company_risk_trend;"
	broken := strings.Replace(string(baseline), marker, "SELECT 1 / 0;\n"+marker, 1)
	if broken == string(baseline) {
		t.Fatal("failure injection marker was not found")
	}
	dir := t.TempDir()
	if err = os.WriteFile(filepath.Join(dir, "20260723120000_baseline.sql"), []byte(broken), 0o600); err != nil {
		t.Fatalf("write broken baseline: %v", err)
	}
	provider := newProvider(t, database, os.DirFS(dir))
	if _, err = provider.Up(ctx); err == nil {
		t.Fatal("broken baseline unexpectedly succeeded")
	}
	assertNoApplicationSchemas(t, ctx, database)
	var appliedHead int
	if err = database.QueryRowContext(ctx, `
		SELECT count(*) FROM public.goose_db_version
		WHERE is_applied AND version_id=$1
	`, baselineVersion).Scan(&appliedHead); err != nil {
		t.Fatalf("inspect failed baseline version: %v", err)
	}
	if appliedHead != 0 {
		t.Fatalf("failed baseline recorded %d head rows, want zero", appliedHead)
	}
}

func openMigrationDatabase(t *testing.T) (*sql.DB, context.Context) {
	t.Helper()
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	t.Cleanup(cancel)
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open PostgreSQL: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("close PostgreSQL: %v", closeErr)
		}
	})
	if err = database.PingContext(ctx); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}
	var version int
	if err = database.QueryRowContext(ctx, `SHOW server_version_num`).Scan(&version); err != nil {
		t.Fatalf("read PostgreSQL version: %v", err)
	}
	if version < 180000 || version >= 190000 {
		t.Fatalf("migration integration requires PostgreSQL 18, got %d", version)
	}
	return database, ctx
}

func resetMigrationDatabase(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()
	if _, err := database.ExecContext(ctx, `
		DROP SCHEMA IF EXISTS indicators CASCADE;
		DROP SCHEMA IF EXISTS partnerships CASCADE;
		DROP SCHEMA IF EXISTS public CASCADE;
		CREATE SCHEMA public;
		ALTER SCHEMA public OWNER TO pg_database_owner;
		COMMENT ON SCHEMA public IS 'standard public schema';
		GRANT ALL ON SCHEMA public TO pg_database_owner;
		GRANT USAGE ON SCHEMA public TO PUBLIC;
		DROP ROLE IF EXISTS adalqarau_pg_observer;
		DROP ROLE IF EXISTS adalqarau_observer_privileged_fixture;
		SELECT pg_catalog.set_config('search_path', '"$user", public', false);
	`); err != nil {
		t.Fatalf("reset migration database: %v", err)
	}
}

func newProvider(t *testing.T, database *sql.DB, fsys fs.FS) *goose.Provider {
	t.Helper()
	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		database,
		fsys,
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		t.Fatalf("create Goose provider: %v", err)
	}
	return provider
}

func assertBaselineState(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()
	var tables, invalidIndexes, unvalidatedConstraints int
	var riskPopulated, trendPopulated, roleHardened, functionsReal, e2eFunctionACLs bool
	if err := database.QueryRowContext(ctx, `
		SELECT
			count(*) FILTER (WHERE relation.relkind IN ('r','p')),
			count(*) FILTER (WHERE index_catalog.indexrelid IS NOT NULL AND (NOT index_catalog.indisvalid OR NOT index_catalog.indisready))
		FROM pg_catalog.pg_class relation
		INNER JOIN pg_catalog.pg_namespace namespace ON namespace.oid=relation.relnamespace
		LEFT JOIN pg_catalog.pg_index index_catalog ON index_catalog.indexrelid=relation.oid
		WHERE namespace.nspname IN ('public','indicators','partnerships')
	`).Scan(&tables, &invalidIndexes); err != nil {
		t.Fatalf("inspect baseline relations: %v", err)
	}
	if tables != 99 || invalidIndexes != 0 {
		t.Fatalf("baseline tables=%d invalid_indexes=%d, want 99/0", tables, invalidIndexes)
	}
	if err := database.QueryRowContext(ctx, `SELECT count(*) FROM pg_constraint WHERE NOT convalidated`).Scan(&unvalidatedConstraints); err != nil {
		t.Fatalf("inspect unvalidated constraints: %v", err)
	}
	if unvalidatedConstraints != 11 {
		t.Fatalf("unvalidated constraints=%d, want 11", unvalidatedConstraints)
	}
	if err := database.QueryRowContext(ctx, `
		SELECT
			(SELECT relispopulated FROM pg_class WHERE oid='public.mv_company_risk'::regclass),
			(SELECT relispopulated FROM pg_class WHERE oid='public.mv_company_risk_trend'::regclass),
			(SELECT NOT rolcanlogin AND NOT rolinherit AND NOT rolsuper AND NOT rolcreatedb
			 FROM pg_roles WHERE rolname='adalqarau_pg_observer'),
			length(pg_get_functiondef('public.complete_e2e_run_recovery(uuid,integer)'::regprocedure)) > 1000
			AND length(pg_get_functiondef('partnerships.guard_joint_bidders_staging_mutation()'::regprocedure)) > 500,
			(SELECT bool_and(has_function_privilege(current_user, function_oid, 'EXECUTE'))
				AND bool_and(NOT has_function_privilege('adalqarau_pg_observer', function_oid, 'EXECUTE'))
			 FROM (VALUES
				('public.claim_e2e_test_suite_owner(uuid,integer,interval)'::regprocedure),
				('public.heartbeat_e2e_test_suite_owner(uuid,integer,interval)'::regprocedure),
				('public.release_e2e_test_suite_owner(uuid,integer)'::regprocedure),
				('public.start_e2e_run_recovery(uuid,integer)'::regprocedure),
				('public.rollback_e2e_run_business_state(uuid,integer)'::regprocedure),
				('public.complete_e2e_run_recovery(uuid,integer)'::regprocedure)
			 ) AS lifecycle_functions(function_oid))
	`).Scan(&riskPopulated, &trendPopulated, &roleHardened, &functionsReal, &e2eFunctionACLs); err != nil {
		t.Fatalf("inspect baseline behavior objects: %v", err)
	}
	if !riskPopulated || !trendPopulated || !roleHardened || !functionsReal || !e2eFunctionACLs {
		t.Fatalf(
			"baseline behavior objects populated=%t/%t role=%t functions=%t e2e_function_acls=%t",
			riskPopulated, trendPopulated, roleHardened, functionsReal, e2eFunctionACLs,
		)
	}
	var roles, regions, configs, weights, flags, requests, runs int
	var requestedGeneration, publishedGeneration, analyticsGeneration int64
	var requestReason string
	if err := database.QueryRowContext(ctx, `
		SELECT
			(SELECT count(*) FROM user_roles),
			(SELECT count(*) FROM regions),
			(SELECT count(*) FROM service_config),
			(SELECT count(*) FROM indicator_weights),
			(SELECT count(*) FROM indicator_access_flags),
			(SELECT count(*) FROM partnerships.joint_bidders_recalculation_request),
			(SELECT count(*) FROM partnerships.joint_bidders_recalculation_runs),
			requested_generation,
			published_generation,
			analytics_generation,
			request_reason
		FROM partnerships.joint_bidders_recalculation_request
		WHERE singleton
	`).Scan(
		&roles, &regions, &configs, &weights, &flags, &requests, &runs,
		&requestedGeneration, &publishedGeneration, &analyticsGeneration, &requestReason,
	); err != nil {
		t.Fatalf("inspect canonical seeds: %v", err)
	}
	if !slices.Equal([]int{roles, regions, configs, weights, flags, requests, runs}, []int{3, 21, 28, 5, 14, 1, 0}) {
		t.Fatalf("canonical seed counts=%v", []int{roles, regions, configs, weights, flags, requests, runs})
	}
	if requestedGeneration != 1 || publishedGeneration != 0 || analyticsGeneration != 0 ||
		requestReason != "fresh baseline initialization; capacity attestation required" {
		t.Fatalf(
			"joint-bidder seed generation=%d published=%d analytics=%d reason=%q",
			requestedGeneration, publishedGeneration, analyticsGeneration, requestReason,
		)
	}
}

func assertNoApplicationSchemas(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()
	var exists bool
	if err := database.QueryRowContext(ctx, `
		SELECT to_regnamespace('indicators') IS NOT NULL OR to_regnamespace('partnerships') IS NOT NULL
	`).Scan(&exists); err != nil {
		t.Fatalf("inspect application schemas: %v", err)
	}
	if exists {
		t.Fatal("failed baseline left application schemas behind")
	}
}
