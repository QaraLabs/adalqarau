package migrations

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const (
	baselineVersion = int64(20260723120000)
	legacyCommit    = "b7366e452fb004c9ed79264f5de8a7f7208268d7"
)

var legacyVersions = []int64{
	0,
	20260625000000, 20260626000000,
	20260627000000, 20260627001000, 20260627002000, 20260627003000,
	20260627004000, 20260627005000, 20260627006000, 20260627007000,
	20260627008000, 20260627009000, 20260629090000, 20260630160000,
	20260708090000, 20260713170000,
	20260715120000, 20260715120001, 20260715130000,
	20260715140000, 20260715140001,
	20260716130000, 20260716130001, 20260716130002, 20260716130400,
	20260716130500, 20260716131000, 20260716150000, 20260716151000,
	20260716152000,
	20260722100000, 20260722110000, 20260722120000, 20260722130000,
	20260722131000, 20260722140000, 20260722141000, 20260722230000,
	20260723010000, baselineVersion,
}

type catalogManifest struct {
	BaselineVersion int64  `json:"baseline_version"`
	LegacyCommit    string `json:"legacy_commit"`
	PostgresMajor   int    `json:"postgres_major"`
	SchemaSHA256    string `json:"schema_sha256"`
	DataSHA256      string `json:"data_sha256"`
}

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

	results, err = provider.UpTo(ctx, baselineVersion)
	if err != nil {
		t.Fatalf("repeat baseline migration: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("repeat baseline applied %d migrations, want zero", len(results))
	}

	seedLegacyHistory(t, ctx, database)
	beforeID, beforeCreatedAt := baselineHistoryIdentity(t, ctx, database)
	provider = newProvider(t, database, os.DirFS("../../../migrations"))
	results, err = provider.UpTo(ctx, baselineVersion)
	if err != nil {
		t.Fatalf("run baseline source against full legacy history: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("full-history database applied %d migrations, want zero", len(results))
	}

	compactSQL, err := os.ReadFile(filepath.Join(
		"..", "..", "..", "..", "..", ".github", "scripts", "compact-goose-history.sql",
	))
	if err != nil {
		t.Fatalf("read Goose compaction script: %v", err)
	}
	if _, err = database.ExecContext(ctx, string(compactSQL)); err != nil {
		t.Fatalf("compact Goose history: %v", err)
	}
	assertCompactedHistory(t, ctx, database, beforeID, beforeCreatedAt)

	results, err = provider.UpTo(ctx, baselineVersion)
	if err != nil {
		t.Fatalf("run baseline migration after history compaction: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("post-compaction migrator applied %d migrations, want zero", len(results))
	}

	futureDir := t.TempDir()
	baseline, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", "20260723120000_baseline.sql"))
	if err != nil {
		t.Fatalf("read baseline source: %v", err)
	}
	if err = os.WriteFile(filepath.Join(futureDir, "20260723120000_baseline.sql"), baseline, 0o600); err != nil {
		t.Fatalf("write future fixture baseline: %v", err)
	}
	const future = `-- +goose Up
CREATE TABLE public.baseline_future_compatibility(id BIGINT PRIMARY KEY);
-- +goose Down
DROP TABLE public.baseline_future_compatibility;
`
	if err = os.WriteFile(filepath.Join(futureDir, "20260723120001_future.sql"), []byte(future), 0o600); err != nil {
		t.Fatalf("write future migration fixture: %v", err)
	}
	futureProvider := newProvider(t, database, os.DirFS(futureDir))
	results, err = futureProvider.Up(ctx)
	if err != nil {
		t.Fatalf("apply future migration after compaction: %v", err)
	}
	if len(results) != 1 || results[0].Source.Version != baselineVersion+1 {
		t.Fatalf("future migration results = %+v, want only %d", results, baselineVersion+1)
	}
	if _, err = futureProvider.Down(ctx); err != nil {
		t.Fatalf("remove synthetic future migration fixture: %v", err)
	}
}

func TestBaselineCatalogFingerprintOnPostgres18(t *testing.T) {
	if os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_PSQL_CONTAINER") == "" {
		t.Skip("catalog fingerprint requires ADALQARAU_MIGRATION_INTEGRATION_PSQL_CONTAINER")
	}
	database, ctx := openMigrationDatabase(t)
	resetMigrationDatabase(t, ctx, database)

	provider := newProvider(t, database, os.DirFS("../../../migrations"))
	results, err := provider.UpTo(ctx, baselineVersion)
	if err != nil {
		t.Fatalf("apply baseline for catalog fingerprint: %v", err)
	}
	if len(results) != 1 || results[0].Source.Version != baselineVersion {
		t.Fatalf("applied migrations = %+v, want baseline %d", results, baselineVersion)
	}
	assertCatalogManifest(t)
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

func assertCatalogManifest(t *testing.T) {
	t.Helper()
	container := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_PSQL_CONTAINER")
	if container == "" {
		t.Fatal("ADALQARAU_MIGRATION_INTEGRATION_PSQL_CONTAINER is not set")
	}
	cli := os.Getenv("ADALQARAU_CONTAINER_CLI")
	if cli == "" {
		cli = "docker"
	}
	manifest := readCatalogManifest(t)
	if manifest.BaselineVersion != baselineVersion || manifest.LegacyCommit != legacyCommit || manifest.PostgresMajor != 18 {
		t.Fatalf(
			"catalog manifest targets version=%d commit=%s PostgreSQL=%d",
			manifest.BaselineVersion,
			manifest.LegacyCommit,
			manifest.PostgresMajor,
		)
	}

	schema := runPgDump(t, cli, container, "--schema-only")
	schema = sanitizeDump(schema)
	schema = strings.ReplaceAll(schema, "(", "")
	schema = strings.ReplaceAll(schema, ")", "")
	schema = strings.Join(strings.Fields(schema), " ")
	if got := sha256Hex(schema); got != manifest.SchemaSHA256 {
		t.Fatalf("baseline schema fingerprint=%s, want legacy-chain %s", got, manifest.SchemaSHA256)
	}
	data := sanitizeDump(runPgDump(t, cli, container, "--data-only", "--inserts", "--column-inserts"))
	if got := sha256Hex(data); got != manifest.DataSHA256 {
		t.Fatalf("baseline seed fingerprint=%s, want legacy-chain %s", got, manifest.DataSHA256)
	}
}

func readCatalogManifest(t *testing.T) catalogManifest {
	t.Helper()
	manifestBytes, err := os.ReadFile(filepath.Join("testdata", "20260723120000_catalog_manifest.json"))
	if err != nil {
		t.Fatalf("read catalog manifest: %v", err)
	}
	var manifest catalogManifest
	if err = json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("decode catalog manifest: %v", err)
	}
	return manifest
}

func runPgDump(t *testing.T, cli, container string, args ...string) string {
	t.Helper()
	commandArgs := []string{"exec", container, "pg_dump", "-U", "postgres", "-d", "postgres", "--no-owner", "--exclude-table=public.goose_db_version"}
	commandArgs = append(commandArgs, args...)
	command := exec.CommandContext(t.Context(), cli, commandArgs...)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		t.Fatalf("run pg_dump: %v\n%s", err, stderr.String())
	}
	return string(output)
}

func sanitizeDump(dump string) string {
	lines := strings.Split(dump, "\n")
	filtered := lines[:0]
	for _, line := range lines {
		if strings.HasPrefix(line, `\restrict `) || strings.HasPrefix(line, `\unrestrict `) ||
			strings.HasPrefix(line, "-- Dumped from database version") ||
			strings.HasPrefix(line, "-- Dumped by pg_dump version") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func seedLegacyHistory(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()
	for _, version := range legacyVersions {
		if version == baselineVersion {
			continue
		}
		if _, err := database.ExecContext(ctx, `
			INSERT INTO public.goose_db_version(version_id,is_applied)
			SELECT $1,true
			WHERE NOT EXISTS (
				SELECT 1 FROM public.goose_db_version WHERE version_id=$1 AND is_applied
			)
		`, version); err != nil {
			t.Fatalf("seed legacy Goose version %d: %v", version, err)
		}
	}
}

func baselineHistoryIdentity(t *testing.T, ctx context.Context, database *sql.DB) (int64, time.Time) {
	t.Helper()
	var id int64
	var createdAt time.Time
	if err := database.QueryRowContext(ctx, `
		SELECT id,tstamp FROM public.goose_db_version
		WHERE version_id=$1 AND is_applied
	`, baselineVersion).Scan(&id, &createdAt); err != nil {
		t.Fatalf("read baseline history identity: %v", err)
	}
	return id, createdAt
}

func assertCompactedHistory(
	t *testing.T,
	ctx context.Context,
	database *sql.DB,
	wantID int64,
	wantCreatedAt time.Time,
) {
	t.Helper()
	var count int
	var id, version int64
	var applied bool
	var createdAt time.Time
	if err := database.QueryRowContext(ctx, `
		SELECT count(*) OVER(),id,version_id,is_applied,tstamp
		FROM public.goose_db_version
	`).Scan(&count, &id, &version, &applied, &createdAt); err != nil {
		t.Fatalf("inspect compacted Goose history: %v", err)
	}
	if count != 1 || id != wantID || version != baselineVersion || !applied || !createdAt.Equal(wantCreatedAt) {
		t.Fatalf("compacted history count=%d id=%d version=%d applied=%t timestamp=%s; want retained id=%d timestamp=%s",
			count, id, version, applied, createdAt, wantID, wantCreatedAt)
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

func TestLegacyMigrationHashManifestMatchesArchivedCommit(t *testing.T) {
	manifest := readCatalogManifest(t)
	if manifest.LegacyCommit != legacyCommit {
		t.Fatalf("legacy commit=%q, want pinned %q", manifest.LegacyCommit, legacyCommit)
	}
	content, err := os.ReadFile(filepath.Join("testdata", "legacy_migrations.sha256"))
	if err != nil {
		t.Fatalf("read legacy hash manifest: %v", err)
	}

	hashes := make(map[string]string)
	var manifestFiles []string
	for _, line := range strings.Split(string(content), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || len(fields[0]) != 64 || !strings.HasSuffix(fields[1], ".sql") {
			t.Fatalf("invalid legacy hash manifest line %q", line)
		}
		if _, duplicate := hashes[fields[1]]; duplicate {
			t.Fatalf("duplicate legacy migration filename %q", fields[1])
		}
		hashes[fields[1]] = fields[0]
		manifestFiles = append(manifestFiles, fields[1])
	}
	slices.Sort(manifestFiles)

	repositoryRoot := filepath.Join("..", "..", "..", "..", "..")
	command := exec.CommandContext(
		t.Context(),
		"git", "-C", repositoryRoot, "ls-tree", "-r", "--name-only", legacyCommit, "--", "src/backend/migrations",
	)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("list archived migrations at %s: %v\n%s", legacyCommit, err, output)
	}
	var archivedFiles []string
	for _, path := range strings.Fields(string(output)) {
		archivedFiles = append(archivedFiles, filepath.Base(path))
	}
	slices.Sort(archivedFiles)
	if !slices.Equal(manifestFiles, archivedFiles) {
		t.Fatalf("legacy manifest filenames=%v, archived filenames=%v", manifestFiles, archivedFiles)
	}

	for _, filename := range archivedFiles {
		object := legacyCommit + ":src/backend/migrations/" + filename
		command = exec.CommandContext(t.Context(), "git", "-C", repositoryRoot, "show", object)
		contents, showErr := command.Output()
		if showErr != nil {
			t.Fatalf("read archived migration %s: %v", object, showErr)
		}
		if got := sha256Hex(string(contents)); got != hashes[filename] {
			t.Fatalf("archived migration %s SHA-256=%s, want %s", filename, got, hashes[filename])
		}
	}
}
