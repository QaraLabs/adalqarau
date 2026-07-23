package migrations

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	internaldb "github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"
)

const (
	migrationRoundTripBaseline       = int64(20260715140001)
	migrationPreviousRelease         = int64(20260716131000)
	migrationRoundTripPrevious       = int64(20260716152000)
	migrationThresholdVersion        = int64(20260722100000)
	storageTuningPredecessorVersion  = int64(20260722120000)
	storageTuningIndexDropVersion    = int64(20260722130000)
	storageTuningLatestVersion       = int64(20260722131000)
	migrationPublicationVersion      = int64(20260722230000)
	migrationJointBidderLatest       = int64(20260723010000)
	migrationRoundTripLatest         = int64(20260723120000)
	migrationRoundTripCount          = 19
	interruptedDropIndexPollInterval = 25 * time.Millisecond
)

func TestMigrationChainRoundTripOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()

	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("close ephemeral PostgreSQL: %v", closeErr)
		}
	})
	if pingErr := database.PingContext(ctx); pingErr != nil {
		t.Fatalf("ping ephemeral PostgreSQL: %v", pingErr)
	}
	resetMigrationIntegrationDatabase(t, ctx, database)

	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		database,
		os.DirFS("../../../migrations"),
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		t.Fatalf("create Goose v3.27 migration provider: %v", err)
	}

	initialResults, err := provider.Up(ctx)
	if err != nil {
		t.Fatalf("apply complete migration chain: %v", err)
	}
	if len(initialResults) <= migrationRoundTripCount {
		t.Fatalf(
			"complete migration chain applied %d migrations, want more than %d",
			len(initialResults),
			migrationRoundTripCount,
		)
	}
	assertMigrationVersion(t, ctx, provider, migrationRoundTripLatest)
	assertQueryStatisticsAccess(t, ctx, database)
	assertTenderClaimIndexFootprint(t, ctx, database, false, 3)
	assertStorageTuningState(t, ctx, database)

	// The joint-bidder schema cutover is deliberately forward-only. Its exact
	// committed-layout upgrade path is exercised separately below instead of
	// pretending a no-op Down reconstructs the pre-cutover catalog.
}

func TestJointBidderArityPreflightOnPreviousReleasePostgres18(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	container := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_PSQL_CONTAINER")
	containerCLI := os.Getenv("ADALQARAU_CONTAINER_CLI")
	if containerCLI == "" {
		containerCLI = "docker"
	}
	if dsn == "" || container == "" {
		t.Skip("PostgreSQL 18 preflight test container is not configured")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()

	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open PostgreSQL 18 preflight database: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("close PostgreSQL 18 preflight database: %v", closeErr)
		}
	})
	if pingErr := database.PingContext(ctx); pingErr != nil {
		t.Fatalf("ping PostgreSQL 18 preflight database: %v", pingErr)
	}
	var serverVersion int
	if versionErr := database.QueryRowContext(ctx, "SHOW server_version_num").Scan(&serverVersion); versionErr != nil {
		t.Fatalf("read PostgreSQL server version: %v", versionErr)
	}
	if serverVersion < 180000 || serverVersion >= 190000 {
		t.Fatalf("preflight integration requires PostgreSQL 18, got server_version_num=%d", serverVersion)
	}

	resetMigrationIntegrationDatabase(t, ctx, database)
	provider := newMigrationIntegrationProvider(t, database)
	if _, upErr := provider.UpTo(ctx, migrationPreviousRelease); upErr != nil {
		t.Fatalf("apply migrations through previous release boundary: %v", upErr)
	}
	assertMigrationVersion(t, ctx, provider, migrationPreviousRelease)
	var legacyTablesPresent, candidateTablesAbsent bool
	if queryErr := database.QueryRowContext(ctx, `
		SELECT to_regclass('partnerships.joint_bidders_2_years') IS NOT NULL
		   AND to_regclass('partnerships.joint_bidders_3_years') IS NOT NULL,
		       to_regclass('partnerships.joint_bidders_recalculation_request') IS NULL
		   AND to_regclass('partnerships.joint_bidders_2_identity') IS NULL
		   AND to_regclass('partnerships.joint_bidders_3_identity') IS NULL
	`).Scan(&legacyTablesPresent, &candidateTablesAbsent); queryErr != nil {
		t.Fatalf("inspect previous-release joint-bidder schema: %v", queryErr)
	}
	if !legacyTablesPresent || !candidateTablesAbsent {
		t.Fatalf("previous-release schema legacy=%t candidate_tables_absent=%t", legacyTablesPresent, candidateTablesAbsent)
	}

	preflightPath := filepath.Join("..", "..", "..", "..", "..", ".github", "scripts", "joint-bidder-arity-preflight.sql")
	checkPath := filepath.Join("..", "..", "..", "..", "..", ".github", "scripts", "check-joint-bidder-arity-preflight.sh")
	preflight, readErr := os.ReadFile(preflightPath)
	if readErr != nil {
		t.Fatalf("read exact arity preflight: %v", readErr)
	}

	const baseFixture = `
		INSERT INTO partnerships.joint_bidders_2_years(id,participant_bin_1,participant_bin_2,year,month)
		VALUES(7101,'PAIR-A','PAIR-B',2020,1);
		INSERT INTO partnerships.joint_bidders_3_years(id,participant_bin_1,participant_bin_2,participant_bin_3,year,month)
		VALUES(7102,'TRIPLE-A','TRIPLE-B','TRIPLE-C',2020,1);
		INSERT INTO indicator_events(indicator,indicator_id,status,login)
		VALUES(7,7101,1,'preflight-pair'),(7,7102,1,'preflight-triple'),(8,7999,1,'preflight-ignored');
	`
	fixtures := []struct {
		name        string
		arrangeSQL  string
		wantOutput  string
		wantFailure bool
	}{
		{name: "pass", wantOutput: "1|1|0|0|0\n"},
		{
			name: "ambiguous event",
			arrangeSQL: `
				INSERT INTO partnerships.joint_bidders_2_years(id,participant_bin_1,participant_bin_2,year,month)
				VALUES(7103,'AMBIGUOUS-A','AMBIGUOUS-B',2020,1);
				INSERT INTO partnerships.joint_bidders_3_years(id,participant_bin_1,participant_bin_2,participant_bin_3,year,month)
				VALUES(7103,'AMBIGUOUS-A','AMBIGUOUS-B','AMBIGUOUS-C',2020,1);
				INSERT INTO indicator_events(indicator,indicator_id,status,login)
				VALUES(7,7103,1,'preflight-ambiguous');
			`,
			wantOutput: "1|1|1|0|0\n", wantFailure: true,
		},
		{
			name: "missing event",
			arrangeSQL: `INSERT INTO indicator_events(indicator,indicator_id,status,login)
				VALUES(7,7104,1,'preflight-missing')`,
			wantOutput: "1|1|0|1|0\n", wantFailure: true,
		},
		{
			name: "active E2E journal",
			arrangeSQL: `
				INSERT INTO users(id,username,provider,google_sub,google_email)
				VALUES(7100,'preflight-e2e','e2e',NULL,NULL);
				INSERT INTO e2e_test_credentials(app_user_id,authula_user_id,password_hash,enabled)
				VALUES(7100,'preflight-authula','preflight-hash',true);
				INSERT INTO e2e_test_runs(run_id,app_user_id,expires_at)
				VALUES('71000000-0000-0000-0000-000000000000',7100,NOW()+INTERVAL '1 hour');
				INSERT INTO e2e_indicator_rollback_journal(
				 run_id,e2e_actor_id,relation_name,indicator,entity_id,before_fields,expected_after_fields)
				VALUES('71000000-0000-0000-0000-000000000000',7100,
				 'partnerships.joint_bidders_2_years'::regclass,7,7101,'{}','{}');
			`,
			wantOutput: "1|1|0|0|1\n", wantFailure: true,
		},
	}

	var databaseName string
	if queryErr := database.QueryRowContext(ctx, "SELECT current_database()").Scan(&databaseName); queryErr != nil {
		t.Fatalf("read PostgreSQL 18 preflight database name: %v", queryErr)
	}

	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			if _, resetErr := database.ExecContext(ctx, `
				TRUNCATE e2e_indicator_rollback_journal,e2e_test_sessions,e2e_test_run_leases,
				 e2e_test_runs,e2e_test_credentials,indicator_events,
				 partnerships.joint_bidders_2_years,partnerships.joint_bidders_3_years RESTART IDENTITY CASCADE;
				DELETE FROM users WHERE username='preflight-e2e';
			`); resetErr != nil {
				t.Fatalf("reset preflight fixture: %v", resetErr)
			}
			if _, seedErr := database.ExecContext(ctx, baseFixture+fixture.arrangeSQL); seedErr != nil {
				t.Fatalf("seed preflight fixture: %v", seedErr)
			}

			command := exec.CommandContext(ctx, containerCLI, "exec", "-i", container,
				"psql", "-X", "-qAt", "-F", "|", "-v", "ON_ERROR_STOP=1", "-U", "postgres", "-d", databaseName, "-f", "-")
			command.Stdin = bytes.NewReader(preflight)
			var commandStderr bytes.Buffer
			command.Stderr = &commandStderr
			output, commandErr := command.Output()
			if commandErr != nil {
				t.Fatalf("execute exact arity preflight: %v\n%s", commandErr, commandStderr.Bytes())
			}
			if string(output) != fixture.wantOutput {
				t.Fatalf("arity preflight output = %q, want %q", output, fixture.wantOutput)
			}

			resultPath := filepath.Join(t.TempDir(), "preflight.txt")
			if writeErr := os.WriteFile(resultPath, output, 0o600); writeErr != nil {
				t.Fatalf("write preflight result: %v", writeErr)
			}
			checkErr := exec.CommandContext(ctx, "bash", checkPath, resultPath).Run()
			if (checkErr != nil) != fixture.wantFailure {
				t.Fatalf("preflight checker error = %v, want failure %t", checkErr, fixture.wantFailure)
			}
		})
	}
}

func TestFrequentCobiddersThresholdMigrationOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()

	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("close ephemeral PostgreSQL: %v", closeErr)
		}
	})
	if pingErr := database.PingContext(ctx); pingErr != nil {
		t.Fatalf("ping ephemeral PostgreSQL: %v", pingErr)
	}

	t.Run("production upgrade from 50", func(t *testing.T) {
		resetMigrationIntegrationDatabase(t, ctx, database)
		provider := newMigrationIntegrationProvider(t, database)
		if _, upErr := provider.UpTo(ctx, migrationRoundTripPrevious); upErr != nil {
			t.Fatalf("apply migrations through previous production version: %v", upErr)
		}
		result, updateErr := database.ExecContext(
			ctx,
			`UPDATE public.service_config
			 SET value = '50', updated_at = TIMESTAMP '2000-01-01 00:00:00'
			 WHERE key = 'frequent_cobidders_threshold'`,
		)
		if updateErr != nil {
			t.Fatalf("arrange production threshold: %v", updateErr)
		}
		rowsAffected, rowsErr := result.RowsAffected()
		if rowsErr != nil {
			t.Fatalf("read arranged production threshold row count: %v", rowsErr)
		}
		if rowsAffected != 1 {
			t.Fatalf("arranged production threshold rows = %d, want 1", rowsAffected)
		}

		if _, applyErr := provider.ApplyVersion(ctx, migrationThresholdVersion, true); applyErr != nil {
			t.Fatalf("apply threshold migration: %v", applyErr)
		}
		assertFrequentCobiddersThreshold(t, ctx, database, "50")
		for _, table := range []string{
			"partnerships.joint_bidders_recalculation_runs",
			"partnerships.joint_bidders_recalculation_batches",
			"partnerships.joint_bidders_tender_membership_snapshot",
			"partnerships.joint_bidders_2_shadow",
			"partnerships.joint_bidders_3_shadow",
		} {
			var exists bool
			if queryErr := database.QueryRowContext(
				ctx,
				"SELECT to_regclass($1) IS NOT NULL",
				table,
			).Scan(&exists); queryErr != nil {
				t.Fatalf("inspect transition table %s: %v", table, queryErr)
			}
			if !exists {
				t.Fatalf("transition table %s was not created", table)
			}
		}
		var buildingRuns int
		if queryErr := database.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM partnerships.joint_bidders_recalculation_runs
			WHERE status = 'building' AND target_threshold = 70
		`).Scan(&buildingRuns); queryErr != nil {
			t.Fatalf("inspect seeded transition run: %v", queryErr)
		}
		if buildingRuns != 1 {
			t.Fatalf("seeded transition runs = %d, want 1", buildingRuns)
		}
	})

	t.Run("exact committed 20260722100000 upgrade path preserves stable event ids", func(t *testing.T) {
		resetMigrationIntegrationDatabase(t, ctx, database)
		provider := newMigrationIntegrationProvider(t, database)
		if _, upErr := provider.UpTo(ctx, migrationThresholdVersion); upErr != nil {
			t.Fatalf("apply exact committed threshold layout: %v", upErr)
		}
		if _, seedErr := database.ExecContext(ctx, `
			INSERT INTO partnerships.joint_bidders_2_years(id,participant_bin_1,participant_bin_2,year,month,created_at)
			VALUES(9001,'UP-A','UP-B',2016,1,'2017-02-03T04:05:06Z');
			INSERT INTO partnerships.joint_bidders_3_years(id,participant_bin_1,participant_bin_2,participant_bin_3,year,month,created_at)
			VALUES(9002,'UP-A','UP-B','UP-C',2016,1,'2018-03-04T05:06:07Z');
			INSERT INTO indicator_events(indicator,indicator_id,status,login) VALUES(41,9001,2,'upgrade'),(42,9002,2,'upgrade');
		`); seedErr != nil {
			t.Fatalf("seed committed-layout identities and history: %v", seedErr)
		}
		if _, applyErr := provider.ApplyVersion(ctx, migrationPublicationVersion, true); applyErr != nil {
			t.Fatalf("upgrade exact committed publication layout: %v", applyErr)
		}
		if _, applyErr := provider.ApplyVersion(ctx, migrationJointBidderLatest, true); applyErr != nil {
			t.Fatalf("upgrade stable workflow layout: %v", applyErr)
		}
		if _, seedErr := database.ExecContext(ctx, `
			INSERT INTO partnerships.joint_bidders_recalculation_runs(generation,target_threshold,through_year)
			SELECT requested_generation,70,2016 FROM partnerships.joint_bidders_recalculation_request WHERE singleton;
		`); seedErr != nil {
			t.Fatalf("seed old-writer fence run: %v", seedErr)
		}
		legacyWrites := []struct{ name, sql string }{
			{name: "pair", sql: `WITH mutated AS (
				INSERT INTO partnerships.joint_bidders_2_shadow(run_id,participant_bin_1,participant_bin_2,year,month)
				SELECT id,'LEGACY-A','LEGACY-B',2016,1 FROM partnerships.joint_bidders_recalculation_runs WHERE status='building' RETURNING run_id
			), rejected AS (
				INSERT INTO partnerships.joint_bidders_pair_packets(run_id,year,month,scope,trd_buy_id,region_id,candidate_start,candidate_end,member_count,input_row_count,candidate_count,candidate_checksum,output_row_count,output_checksum)
				SELECT run_id,2016,1,2,1,1,0,1,2,2,1,0,1,0 FROM mutated RETURNING run_id
			) SELECT COUNT(*) FROM rejected`},
			{name: "triple", sql: `WITH mutated AS (
				INSERT INTO partnerships.joint_bidders_3_shadow(run_id,participant_bin_1,participant_bin_2,participant_bin_3,year,month)
				SELECT id,'LEGACY-A','LEGACY-B','LEGACY-C',2016,1 FROM partnerships.joint_bidders_recalculation_runs WHERE status='building' RETURNING run_id
			), rejected AS (
				INSERT INTO partnerships.joint_bidders_triple_packets(run_id,year,month,anchor_bin,candidate_start,candidate_end,candidate_count,input_row_count,candidate_checksum,validated,publication_validated,output_row_count,output_checksum)
				SELECT run_id,2016,1,'LEGACY-A',0,1,1,1,0,true,false,0,0 FROM mutated RETURNING run_id
			) SELECT COUNT(*) FROM rejected`},
		}
		for _, legacy := range legacyWrites {
			if _, writeErr := database.ExecContext(ctx, legacy.sql); writeErr == nil || !strings.Contains(writeErr.Error(), "cannot insert into view") {
				t.Fatalf("legacy %s writer fence error = %v", legacy.name, writeErr)
			}
		}
		var legacyMutations int
		if queryErr := database.QueryRowContext(ctx, `
			SELECT (SELECT COUNT(*) FROM partnerships.joint_bidders_2_shadow WHERE participant_bin_1='LEGACY-A')+
			       (SELECT COUNT(*) FROM partnerships.joint_bidders_3_shadow WHERE participant_bin_1='LEGACY-A')
		`).Scan(&legacyMutations); queryErr != nil || legacyMutations != 0 {
			t.Fatalf("legacy failed writes left %d mutations, %v", legacyMutations, queryErr)
		}
		if _, cutoverErr := database.ExecContext(ctx, `
			INSERT INTO partnerships.joint_bidders_2_years(id,generation,participant_bin_1,participant_bin_2,year,month)
			VALUES(9001,2,'UP-A','UP-B',2016,1);
			INSERT INTO partnerships.joint_bidders_3_years(id,generation,participant_bin_1,participant_bin_2,participant_bin_3,year,month)
			VALUES(9002,2,'UP-A','UP-B','UP-C',2016,1);
			UPDATE partnerships.joint_bidders_recalculation_request
			SET active_serving_generation=2,active_serving_through_year=2016 WHERE singleton;
		`); cutoverErr != nil {
			t.Fatalf("simulate generation cutover with stable ids: %v", cutoverErr)
		}
		var resolved int
		if queryErr := database.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM indicator_events event
			WHERE (event.indicator=41 AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_2_active live WHERE live.id=event.indicator_id))
			   OR (event.indicator=42 AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_3_active live WHERE live.id=event.indicator_id))
		`).Scan(&resolved); queryErr != nil || resolved != 2 {
			t.Fatalf("events resolved across cutover = %d, %v; want 2", resolved, queryErr)
		}
		var pairCreatedAt, tripleCreatedAt time.Time
		if queryErr := database.QueryRowContext(ctx, `
			SELECT pair.created_at,triple.created_at FROM partnerships.joint_bidders_2_identity pair
			CROSS JOIN partnerships.joint_bidders_3_identity triple WHERE pair.id=9001 AND triple.id=9002
		`).Scan(&pairCreatedAt, &tripleCreatedAt); queryErr != nil ||
			!pairCreatedAt.Equal(time.Date(2017, 2, 3, 4, 5, 6, 0, time.UTC)) ||
			!tripleCreatedAt.Equal(time.Date(2018, 3, 4, 5, 6, 7, 0, time.UTC)) {
			t.Fatalf("stable identity timestamps = (%s,%s), %v", pairCreatedAt, tripleCreatedAt, queryErr)
		}
		var oldLayoutRenamed bool
		if queryErr := database.QueryRowContext(ctx, `SELECT to_regclass('partnerships.joint_bidders_triple_packets_20260722100000') IS NOT NULL`).Scan(&oldLayoutRenamed); queryErr != nil || !oldLayoutRenamed {
			t.Fatalf("committed packet layout transformed = %t, %v", oldLayoutRenamed, queryErr)
		}
	})

	invalidTransitions := []struct {
		name       string
		arrangeSQL string
		wantError  string
	}{
		{
			name: "missing value",
			arrangeSQL: `DELETE FROM public.service_config
				WHERE key = 'frequent_cobidders_threshold'`,
			wantError: "frequent_cobidders_threshold service config is required",
		},
		{
			name: "malformed value",
			arrangeSQL: `UPDATE public.service_config
				SET value = 'not-a-number'
				WHERE key = 'frequent_cobidders_threshold'`,
			wantError: "frequent_cobidders_threshold must be numeric",
		},
		{
			name: "unexpected value",
			arrangeSQL: `UPDATE public.service_config
				SET value = '65'
				WHERE key = 'frequent_cobidders_threshold'`,
			wantError: "must be 50 during guarded transition or already be 70",
		},
	}
	for _, tt := range invalidTransitions {
		t.Run(tt.name, func(t *testing.T) {
			resetMigrationIntegrationDatabase(t, ctx, database)
			provider := newMigrationIntegrationProvider(t, database)
			if _, upErr := provider.UpTo(ctx, migrationRoundTripPrevious); upErr != nil {
				t.Fatalf("apply migrations through previous production version: %v", upErr)
			}
			if _, arrangeErr := database.ExecContext(ctx, tt.arrangeSQL); arrangeErr != nil {
				t.Fatalf("arrange invalid threshold: %v", arrangeErr)
			}

			_, applyErr := provider.ApplyVersion(ctx, migrationThresholdVersion, true)
			if applyErr == nil {
				t.Fatal("threshold migration accepted invalid configuration")
			}
			if !strings.Contains(applyErr.Error(), tt.wantError) {
				t.Fatalf("threshold migration error = %q, want %q", applyErr, tt.wantError)
			}
		})
	}

	t.Run("fresh migration chain", func(t *testing.T) {
		resetMigrationIntegrationDatabase(t, ctx, database)
		provider := newMigrationIntegrationProvider(t, database)
		if _, upErr := provider.Up(ctx); upErr != nil {
			t.Fatalf("apply fresh migration chain: %v", upErr)
		}
		assertFrequentCobiddersThreshold(t, ctx, database, "70")
	})

	t.Run("forward-only down preserves published catalog", func(t *testing.T) {
		resetMigrationIntegrationDatabase(t, ctx, database)
		provider := newMigrationIntegrationProvider(t, database)
		if _, upErr := provider.Up(ctx); upErr != nil {
			t.Fatalf("apply fresh migration chain: %v", upErr)
		}
		if _, downErr := provider.ApplyVersion(ctx, migrationJointBidderLatest, false); downErr != nil {
			t.Fatalf("apply forward-only publication Down: %v", downErr)
		}
		assertFrequentCobiddersThreshold(t, ctx, database, "70")
		var identityExists bool
		if queryErr := database.QueryRowContext(ctx, `SELECT to_regclass('partnerships.joint_bidders_2_identity') IS NOT NULL`).Scan(&identityExists); queryErr != nil || !identityExists {
			t.Fatalf("forward-only catalog preserved = %t, %v", identityExists, queryErr)
		}
	})
}

func TestFrequentCobiddersPacketizedPublicationOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()

	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("close ephemeral PostgreSQL: %v", closeErr)
		}
	})
	resetMigrationIntegrationDatabase(t, ctx, database)
	provider := newMigrationIntegrationProvider(t, database)
	if _, upErr := provider.Up(ctx); upErr != nil {
		t.Fatalf("apply fresh migration chain: %v", upErr)
	}
	attestAndSeedJointBiddersCandidate(t, ctx, database)

	if _, setupErr := database.ExecContext(ctx, `
		UPDATE service_config
		SET value = '50'
		WHERE key = 'frequent_cobidders_threshold';

		UPDATE partnerships.joint_bidders_recalculation_runs
		SET through_year = 2016
		WHERE status = 'building';

		INSERT INTO contracts (id, trd_buy_id, fin_year, crdate, region_id) VALUES
			(1, 101, 2016, '2016-01-01T00:00:00Z', 7),
			(2, 102, 2016, '2016-01-02T00:00:00Z', 7),
			(3, 103, 2016, '2016-01-03T00:00:00Z', 8),
			(4, 104, 2016, '2016-01-04T00:00:00Z', 7),
			(5, 105, 2016, '2016-02-01T00:00:00Z', 9),
			(6, -1, 2016, '2016-01-05T00:00:00Z', 6);

		INSERT INTO tender_participants (id, trd_buy_id, supplier_id, supplier_bin) VALUES
			(1, 101, 1, 'A'), (2, 101, 2, 'B'), (3, 101, 3, 'C'),
			(4, 101, 1, 'A'),
			(5, 102, 1, 'A'), (6, 102, 2, 'B'), (7, 102, 3, 'C'),
			(8, 103, 1, 'A'), (9, 103, 2, 'B'), (10, 103, 3, 'C'),
			(11, 104, 1, 'A'),
			(12, 105, 4, 'D'), (13, 105, 5, 'E'), (14, 105, 6, 'F'),
			(15, -1, 1, 'A');

		INSERT INTO partnerships.joint_bidders_2_identity(id,participant_bin_1,participant_bin_2,year,month,last_region_id) VALUES
			(8001,'A','B',2016,1,7),(8002,'FUTURE-A','FUTURE-B',2020,1,0);
		INSERT INTO partnerships.joint_bidders_2_workflow(id,status,reason,hidden) VALUES
			(8001,3,'preserve-review',false),(8002,1,'out-of-scope',false);
		INSERT INTO partnerships.joint_bidders_2_years (
			id,participant_bin_1,participant_bin_2,year,month,joint_tender_count
		) VALUES (8001,'A','B',2016,1,99),(8002,'FUTURE-A','FUTURE-B',2020,1,1);

		INSERT INTO indicator_response_cache (
			cache_key, indicator, endpoint, request_hash, request, response, expires_at
		) VALUES
			('joint-cache', 'joint_bidders', '/joint', 'joint-hash', '{}', '{}', NOW() + INTERVAL '1 hour'),
			('home-cache', 'home', '/home', 'home-hash', '{}', '{}', NOW() + INTERVAL '1 hour');
	`); setupErr != nil {
		t.Fatalf("set up packet fixture: %v", setupErr)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("create pgx pool: %v", err)
	}
	t.Cleanup(pool.Close)
	queries := internaldb.New(pool)

	run, err := queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{
			TargetThreshold: 70,
			ThroughYear:     2016,
		},
	)
	if err != nil {
		t.Fatalf("start packetized run: %v", err)
	}
	snapshot, err := prepareJointBiddersSnapshot(ctx, queries, run.ID)
	if err != nil {
		t.Fatalf("prepare packetized membership snapshot: %v", err)
	}
	if !snapshot.Ready || snapshot.MembershipCount != 14 {
		t.Fatalf("prepared snapshot = %+v, want 14 deduplicated memberships", snapshot)
	}
	if _, mutationErr := database.ExecContext(ctx, `
		INSERT INTO tender_participants (id, trd_buy_id, supplier_id, supplier_bin)
		VALUES (100, 101, 100, 'AFTER-SNAPSHOT')
	`); mutationErr != nil {
		t.Fatalf("mutate live membership source after snapshot: %v", mutationErr)
	}
	secondSnapshot, err := queries.PrepareJointBiddersMembershipSnapshot(ctx, run.ID)
	if err != nil {
		t.Fatalf("resume prepared membership snapshot: %v", err)
	}
	if secondSnapshot != snapshot {
		t.Fatalf("resumed snapshot = %+v, want immutable %+v", secondSnapshot, snapshot)
	}
	preflight, err := queries.PreflightJointBiddersRecalculation(ctx, run.ID)
	if err != nil || !preflight.Allowed {
		t.Fatalf("packet fixture capacity preflight = %+v, %v", preflight, err)
	}
	building := isJointBiddersRecalculationBuilding(t, ctx, database)
	if !building {
		t.Fatal("incomplete run was not visible to the analytics guard")
	}
	pairParams := internaldb.ProcessJointBiddersPairBatchParams{
		RunID: run.ID,
		Year:  2016,
		Month: 1,
	}
	for attempt := 1; attempt <= 2; attempt++ {
		var row internaldb.ProcessJointBiddersPairBatchRow
		var processErr error
		if attempt == 1 {
			row, processErr = processJointBiddersPairBatch(ctx, queries, pairParams)
		} else {
			row, processErr = queries.ProcessJointBiddersPairBatch(ctx, pairParams)
		}
		if processErr != nil {
			t.Fatalf("process pair packet attempt %d: %v", attempt, processErr)
		}
		wantUpserted := int32(3)
		if attempt == 2 {
			wantUpserted = 0
		}
		if !row.Completed || row.UpsertedCount != wantUpserted {
			t.Fatalf("pair packet attempt %d = %+v, want %d upserts", attempt, row, wantUpserted)
		}
	}
	if _, relocationErr := database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_pair_aggregates SET month=2
		WHERE run_id=$1 AND year=2016 AND month=1
	`, run.ID); relocationErr == nil || !strings.Contains(relocationErr.Error(), "cannot relocate") {
		t.Fatalf("OLD completed-batch relocation error = %v", relocationErr)
	}
	if _, insertErr := database.ExecContext(ctx, `
		INSERT INTO partnerships.joint_bidders_pair_aggregates(run_id,year,month,scope,participant_bin_1,participant_bin_2,joint_tender_count,region_counts)
		VALUES($1,2016,2,2,'RELOCATE-A','RELOCATE-B',1,'{"9":1}')
	`, run.ID); insertErr != nil {
		t.Fatalf("seed NEW relocation fixture: %v", insertErr)
	}
	if _, relocationErr := database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_pair_aggregates SET month=1
		WHERE run_id=$1 AND year=2016 AND month=2 AND participant_bin_1='RELOCATE-A'
	`, run.ID); relocationErr == nil || !strings.Contains(relocationErr.Error(), "cannot relocate") {
		t.Fatalf("NEW completed-batch relocation error = %v", relocationErr)
	}

	preflight, err = queries.PreflightJointBiddersRecalculation(ctx, run.ID)
	if err != nil || !preflight.Allowed || preflight.TripleCandidates != 3 {
		t.Fatalf("post-pair compact preflight = %+v, %v", preflight, err)
	}
	tripleRow, err := processJointBiddersTripleBatch(ctx, queries, internaldb.ProcessJointBiddersTripleBatchParams{
		RunID: run.ID, Year: 2016, Month: 1,
	})
	if err != nil {
		t.Fatalf("process triple packet: %v", err)
	}
	if !tripleRow.Completed || tripleRow.UpsertedCount != 1 {
		t.Fatalf("triple packet = %+v, want one exact triple", tripleRow)
	}

	var monthTwoShadow int
	if queryErr := database.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM partnerships.joint_bidders_2_shadow
		WHERE run_id = $1 AND month = 2
	`, run.ID).Scan(&monthTwoShadow); queryErr != nil {
		t.Fatalf("inspect isolated pair packet: %v", queryErr)
	}
	if monthTwoShadow != 0 {
		t.Fatalf("January packet staged %d February rows", monthTwoShadow)
	}

	publication, err := queries.PublishJointBiddersRecalculation(ctx, run.ID)
	if err != nil {
		t.Fatalf("try incomplete publication: %v", err)
	}
	if publication.Published {
		t.Fatal("incomplete run was published")
	}
	assertFrequentCobiddersThreshold(t, ctx, database, "50")
	var legacyCount int
	if queryErr := database.QueryRowContext(ctx, `
		SELECT joint_tender_count
		FROM partnerships.joint_bidders_2_active
		WHERE participant_bin_1 = 'A' AND participant_bin_2 = 'B'
		  AND year = 2016 AND month = 1
	`).Scan(&legacyCount); queryErr != nil {
		t.Fatalf("read legacy authoritative row: %v", queryErr)
	}
	if legacyCount != 99 {
		t.Fatalf("incomplete run changed legacy count to %d", legacyCount)
	}

	for month := int32(0); month <= 12; month++ {
		if month == 1 {
			continue
		}
		pair, processErr := processJointBiddersPairBatch(
			ctx,
			queries,
			internaldb.ProcessJointBiddersPairBatchParams{RunID: run.ID, Year: 2016, Month: month},
		)
		if processErr != nil || !pair.Completed {
			t.Fatalf("complete empty pair batch 2016-%02d: %+v, %v", month, pair, processErr)
		}
		triple, processErr := processJointBiddersTripleBatch(
			ctx,
			queries,
			internaldb.ProcessJointBiddersTripleBatchParams{RunID: run.ID, Year: 2016, Month: month},
		)
		if processErr != nil || !triple.Completed {
			t.Fatalf("complete empty triple batch 2016-%02d: %+v, %v", month, triple, processErr)
		}
	}

	if _, tamperErr := database.ExecContext(ctx, `
		ALTER TABLE partnerships.joint_bidders_triple_packets_20260723010000
		DISABLE TRIGGER joint_bidders_triple_packet_immutable_trigger_20260723010000
	`); tamperErr != nil {
		t.Fatalf("disable packet immutability fixture: %v", tamperErr)
	}
	if _, tamperErr := database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_triple_packets_20260723010000
		SET candidate_checksum=candidate_checksum+1
		WHERE run_id=$1 AND year=2016 AND month=1 AND anchor_bin='A'
	`, run.ID); tamperErr != nil {
		t.Fatalf("arrange packet checksum corruption: %v", tamperErr)
	}
	if _, tamperErr := database.ExecContext(ctx, `
		ALTER TABLE partnerships.joint_bidders_triple_packets_20260723010000
		ENABLE TRIGGER joint_bidders_triple_packet_immutable_trigger_20260723010000
	`); tamperErr != nil {
		t.Fatalf("enable packet immutability fixture: %v", tamperErr)
	}
	publication, err = queries.PublishJointBiddersRecalculation(ctx, run.ID)
	if err != nil || publication.Published {
		t.Fatalf("publication accepted corrupt packet checksum: %+v, %v", publication, err)
	}
	if _, restoreErr := database.ExecContext(ctx, `
		ALTER TABLE partnerships.joint_bidders_triple_packets_20260723010000
		DISABLE TRIGGER joint_bidders_triple_packet_immutable_trigger_20260723010000
	`); restoreErr != nil {
		t.Fatalf("disable packet immutability restore: %v", restoreErr)
	}
	if _, restoreErr := database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_triple_packets_20260723010000
		SET candidate_checksum=candidate_checksum-1
		WHERE run_id=$1 AND year=2016 AND month=1 AND anchor_bin='A'
	`, run.ID); restoreErr != nil {
		t.Fatalf("restore packet checksum fixture: %v", restoreErr)
	}
	if _, restoreErr := database.ExecContext(ctx, `
		ALTER TABLE partnerships.joint_bidders_triple_packets_20260723010000
		ENABLE TRIGGER joint_bidders_triple_packet_immutable_trigger_20260723010000
	`); restoreErr != nil {
		t.Fatalf("enable packet immutability restore: %v", restoreErr)
	}

	if _, tamperErr := database.ExecContext(ctx, `ALTER TABLE partnerships.joint_bidders_triple_finalize_batches DISABLE TRIGGER joint_bidders_triple_finalize_immutable_trigger`); tamperErr != nil {
		t.Fatalf("disable final checksum guard: %v", tamperErr)
	}
	if _, tamperErr := database.ExecContext(ctx, `UPDATE partnerships.joint_bidders_triple_finalize_batches SET checksum=checksum+1 WHERE run_id=$1 AND year=2016 AND month=1`, run.ID); tamperErr != nil {
		t.Fatalf("corrupt final output checksum: %v", tamperErr)
	}
	for attempts := 0; attempts < 100; attempts++ {
		publication, err = queries.PublishJointBiddersRecalculation(ctx, run.ID)
		if err != nil || publication.Published {
			t.Fatalf("publication accepted corrupt final output checksum: %+v, %v", publication, err)
		}
		if !publication.Progressed {
			break
		}
	}
	if publication.Progressed {
		t.Fatal("corrupt final output checksum never reached fail-closed validation")
	}
	if _, restoreErr := database.ExecContext(ctx, `UPDATE partnerships.joint_bidders_triple_finalize_batches SET checksum=checksum-1 WHERE run_id=$1 AND year=2016 AND month=1`, run.ID); restoreErr != nil {
		t.Fatalf("restore final output checksum: %v", restoreErr)
	}
	if _, restoreErr := database.ExecContext(ctx, `ALTER TABLE partnerships.joint_bidders_triple_finalize_batches ENABLE TRIGGER joint_bidders_triple_finalize_immutable_trigger`); restoreErr != nil {
		t.Fatalf("enable final checksum guard: %v", restoreErr)
	}

	if _, tamperErr := database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_2_shadow
		SET joint_tender_count = joint_tender_count + 1
		WHERE run_id = $1 AND participant_bin_1 = 'A' AND participant_bin_2 = 'B'
	`, run.ID); tamperErr == nil || !strings.Contains(tamperErr.Error(), "immutable") {
		t.Fatalf("completed shadow immutability error = %v", tamperErr)
	}

	var publishedPairs int32
	var publishedTriples int32
	for attempts := 0; attempts < 1000; attempts++ {
		publication, err = queries.PublishJointBiddersRecalculation(ctx, run.ID)
		if err != nil {
			t.Fatalf("publish exact complete run: %v", err)
		}
		publishedPairs += publication.UpsertedPairs
		publishedTriples += publication.UpsertedTriples
		if publication.Published {
			break
		}
		if !publication.Progressed {
			t.Fatalf("complete publication made no progress: %+v", publication)
		}
	}
	if !publication.Published || publishedPairs != 3 || publishedTriples != 1 {
		t.Fatalf("complete publication = %+v, totals pairs=%d triples=%d", publication, publishedPairs, publishedTriples)
	}
	assertFrequentCobiddersThreshold(t, ctx, database, "70")
	if _, terminalErr := database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_recalculation_batches
		SET checksum=checksum+1 WHERE run_id=$1
	`, run.ID); terminalErr == nil || !strings.Contains(terminalErr.Error(), "terminal run") {
		t.Fatalf("terminal checksum immutability error = %v", terminalErr)
	}
	building = isJointBiddersRecalculationBuilding(t, ctx, database)
	if building {
		t.Fatal("published run still blocks analytics")
	}
	analyticsRetry, retryErr := queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	)
	if retryErr != nil || analyticsRetry.ShouldRun || !analyticsRetry.AnalyticsPending {
		t.Fatalf("published generation analytics retry state = %+v, %v", analyticsRetry, retryErr)
	}
	if _, markErr := queries.MarkJointBiddersAnalyticsCompleted(ctx); markErr != nil {
		t.Fatalf("mark published generation analytics complete: %v", markErr)
	}
	completeRetry, retryErr := queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	)
	if retryErr != nil || completeRetry.ShouldRun || completeRetry.AnalyticsPending {
		t.Fatalf("completed generation unexpectedly reruns = %+v, %v", completeRetry, retryErr)
	}

	var jointCount int
	var participantTotal int
	var percentage string
	var status int
	var reason string
	if queryErr := database.QueryRowContext(ctx, `
		SELECT joint_tender_count, participant_1_total,
		       participant_1_percentage::text, status, reason
		FROM partnerships.joint_bidders_2_active
		WHERE participant_bin_1 = 'A' AND participant_bin_2 = 'B'
		  AND year = 2016 AND month = 1
	`).Scan(&jointCount, &participantTotal, &percentage, &status, &reason); queryErr != nil {
		t.Fatalf("read published pair: %v", queryErr)
	}
	if jointCount != 3 || participantTotal != 5 || percentage != "60.0" {
		t.Fatalf(
			"published pair = count %d, total %d, percentage %s; want 3, 5, 60.0",
			jointCount,
			participantTotal,
			percentage,
		)
	}
	if status != 3 || reason != "preserve-review" {
		t.Fatalf("published pair lost workflow state: status %d, reason %q", status, reason)
	}

	var futureHidden bool
	if queryErr := database.QueryRowContext(ctx, `
		SELECT hidden
		FROM partnerships.joint_bidders_2_active
		WHERE participant_bin_1 = 'FUTURE-A' AND participant_bin_2 = 'FUTURE-B'
	`).Scan(&futureHidden); queryErr != nil {
		t.Fatalf("read future pair after bounded publication: %v", queryErr)
	}
	if futureHidden {
		t.Fatal("bounded publication hid an out-of-scope future pair")
	}
	var jointCacheCount int
	var homeCacheCount int
	if queryErr := database.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE indicator = 'joint_bidders'),
			COUNT(*) FILTER (WHERE indicator = 'home')
		FROM indicator_response_cache
	`).Scan(&jointCacheCount, &homeCacheCount); queryErr != nil {
		t.Fatalf("inspect atomic cache invalidation: %v", queryErr)
	}
	if jointCacheCount != 0 || homeCacheCount != 1 {
		t.Fatalf("cache counts after publication = joint %d, home %d; want 0, 1", jointCacheCount, homeCacheCount)
	}
	if _, seedErr := database.ExecContext(ctx, `
		INSERT INTO partnerships.joint_bidders_recalculation_runs
			(generation, target_threshold, through_year, status, retained_until)
		VALUES
			(1002, 70, 2016, 'failed', NOW() + INTERVAL '7 days'),
			(1003, 70, 2016, 'aborted', NOW() + INTERVAL '7 days'),
			(1004, 70, 2016, 'failed', NOW() + INTERVAL '7 days')
	`); seedErr != nil {
		t.Fatalf("seed retained generations: %v", seedErr)
	}
	var heldRuns int
	if queryErr := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM partnerships.joint_bidders_recalculation_runs WHERE status IN ('published','failed','aborted')`).Scan(&heldRuns); queryErr != nil {
		t.Fatalf("inspect held generations: %v", queryErr)
	}
	if cleanupErr := queries.CleanupRetainedJointBiddersRecalculations(ctx); cleanupErr != nil {
		t.Fatalf("preserve forensic holds: %v", cleanupErr)
	}
	var retainedRuns int
	if queryErr := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM partnerships.joint_bidders_recalculation_runs WHERE status IN ('published','failed','aborted')`).Scan(&retainedRuns); queryErr != nil || retainedRuns != heldRuns {
		t.Fatalf("retained held generations = %d, %v; want %d", retainedRuns, queryErr, heldRuns)
	}
	if _, expireErr := database.ExecContext(ctx, `UPDATE partnerships.joint_bidders_recalculation_runs SET retained_until=NOW()-INTERVAL '1 second' WHERE generation<>(SELECT active_serving_generation FROM partnerships.joint_bidders_recalculation_request WHERE singleton)`); expireErr != nil {
		t.Fatalf("expire forensic holds: %v", expireErr)
	}
	if cleanupErr := queries.CleanupRetainedJointBiddersRecalculations(ctx); cleanupErr != nil {
		t.Fatalf("clean expired generations: %v", cleanupErr)
	}
	if queryErr := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM partnerships.joint_bidders_recalculation_runs WHERE status IN ('published','failed','aborted')`).Scan(&retainedRuns); queryErr != nil || retainedRuns != 2 {
		t.Fatalf("active plus previous terminal generations = %d, %v; want 2", retainedRuns, queryErr)
	}
}

func TestFrequentCobiddersPublicationResumesAtBoundedKeyRangesOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	resetMigrationIntegrationDatabase(t, ctx, database)
	provider := newMigrationIntegrationProvider(t, database)
	if _, upErr := provider.Up(ctx); upErr != nil {
		t.Fatalf("apply fresh migration chain: %v", upErr)
	}
	attestAndSeedJointBiddersCandidate(t, ctx, database)
	if _, err = database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_recalculation_runs
		SET through_year=2016,snapshot_completed_at=NOW(),snapshot_checksum=0,
		    expected_pair_candidates=0,expected_triple_candidates=0
		WHERE status='building';
		INSERT INTO partnerships.joint_bidders_snapshot_batches(run_id,year,month,membership_count,checksum)
		SELECT run.id,2016,month,0,0 FROM partnerships.joint_bidders_recalculation_runs run
		CROSS JOIN generate_series(0,12) month WHERE run.status='building';
		INSERT INTO partnerships.joint_bidders_2_shadow(
		 run_id,participant_bin_1,participant_bin_2,year,month,joint_tender_count,
		 participant_1_total,participant_2_total,participant_1_percentage,
		 participant_2_percentage,max_percentage,region_id
		)
		SELECT run.id,'NEW',lpad(value::text,6,'0'),2016,1,3,3,3,100,100,100,1
		FROM partnerships.joint_bidders_recalculation_runs run
		CROSS JOIN generate_series(1,5001) value WHERE run.status='building';
		INSERT INTO partnerships.joint_bidders_recalculation_batches(
		  run_id,combination_size,year,month,candidate_count,row_count,checksum
		)
		SELECT run.id,size,2016,month,0,
		  CASE WHEN size=2 AND month=1 THEN 5001 ELSE 0 END,
		  CASE WHEN size=2 AND month=1 THEN (
		    SELECT COALESCE(bit_xor(hashtextextended(concat_ws('|',participant_bin_1,
		      participant_bin_2,year,month,joint_tender_count,participant_1_total,
		      participant_2_total,participant_1_percentage,participant_2_percentage,
		      max_percentage,region_id),0)),0)
		    FROM partnerships.joint_bidders_2_shadow shadow WHERE shadow.run_id=run.id
		      AND shadow.year=2016 AND shadow.month=1
		  ) ELSE 0 END
		FROM partnerships.joint_bidders_recalculation_runs run
		CROSS JOIN generate_series(2,3) size CROSS JOIN generate_series(0,12) month
		WHERE run.status='building';
		INSERT INTO partnerships.joint_bidders_2_identity(id,participant_bin_1,participant_bin_2,year,month,last_region_id)
		VALUES(8100,'OLD','ROW',2016,1,1);
		INSERT INTO partnerships.joint_bidders_2_workflow(id) VALUES(8100);
		INSERT INTO indicator_events(indicator,indicator_id,status,login,reason,joint_bidder_arity) VALUES(7,8100,3,'history','removed-key',2);
		INSERT INTO partnerships.joint_bidders_2_years(
		 id,participant_bin_1,participant_bin_2,year,month,joint_tender_count,
		 participant_1_total,participant_2_total,participant_1_percentage,
		 participant_2_percentage,max_percentage,region_id
		) VALUES (8100,'OLD','ROW',2016,1,3,3,3,100,100,100,1);
	`); err != nil {
		t.Fatalf("seed bounded publication fixture: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("create pgx pool: %v", err)
	}
	t.Cleanup(pool.Close)
	queries := internaldb.New(pool)
	run, err := queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	)
	if err != nil {
		t.Fatalf("load bounded publication run: %v", err)
	}

	var sawFullPacket bool
	var interrupted bool
	for attempts := 0; attempts < 100; attempts++ {
		publication, publishErr := queries.PublishJointBiddersRecalculation(ctx, run.ID)
		if publishErr != nil {
			t.Fatalf("publish bounded key packet: %v", publishErr)
		}
		if publication.HiddenPairs > 5000 || publication.UpsertedPairs > 5000 ||
			publication.HiddenTriples > 5000 || publication.UpsertedTriples > 5000 {
			t.Fatalf("publication exceeded 5000-key bound: %+v", publication)
		}
		var activeRows int
		if queryErr := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM partnerships.joint_bidders_2_active WHERE year=2016 AND month=1`).Scan(&activeRows); queryErr != nil {
			t.Fatalf("inspect atomic serving generation: %v", queryErr)
		}
		if !publication.Published && activeRows != 1 {
			t.Fatalf("partial publication exposed %d rows, want prior generation's one row", activeRows)
		}
		if publication.UpsertedPairs == 5000 {
			sawFullPacket = true
			var processed int64
			var complete bool
			if queryErr := database.QueryRowContext(ctx, `
				SELECT processed_key_count,completed
				FROM partnerships.joint_bidders_publication_progress
				WHERE run_id=$1 AND combination_size=2 AND year=2016 AND month=1
			`, run.ID).Scan(&processed, &complete); queryErr != nil {
				t.Fatalf("inspect persisted publication cursor: %v", queryErr)
			}
			if processed != 5000 || complete {
				t.Fatalf("publication cursor processed=%d complete=%t, want 5000 false", processed, complete)
			}
			if _, mutationErr := database.ExecContext(ctx, `
				UPDATE partnerships.joint_bidders_publication_progress
				SET processed_key_count=processed_key_count+1
				WHERE run_id=$1 AND combination_size=2 AND year=2016 AND month=1
			`, run.ID); mutationErr == nil || !strings.Contains(mutationErr.Error(), "publication progress") {
				t.Fatalf("arbitrary publication progress mutation error = %v", mutationErr)
			}
			if _, analystErr := database.ExecContext(ctx, `
				UPDATE partnerships.joint_bidders_2_workflow workflow
				SET status=3,reason='analyst-during-publication',updated_at=NOW()
				FROM partnerships.joint_bidders_2_identity identity
				WHERE workflow.id=identity.id AND identity.participant_bin_1='NEW' AND identity.participant_bin_2='000001'
			`); analystErr != nil {
				t.Fatalf("analyst update during publication: %v", analystErr)
			}
			interrupted = true
			break
		}
		if publication.Published || !publication.Progressed {
			t.Fatalf("publication did not reach a full bounded packet: %+v", publication)
		}
	}
	if !sawFullPacket || !interrupted {
		t.Fatal("publication fixture did not persist a full bounded packet")
	}

	for attempts := 0; attempts < 100; attempts++ {
		publication, publishErr := queries.PublishJointBiddersRecalculation(ctx, run.ID)
		if publishErr != nil {
			t.Fatalf("resume bounded publication: %v", publishErr)
		}
		if publication.Published {
			var visible int
			if queryErr := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM partnerships.joint_bidders_2_active WHERE year=2016 AND month=1 AND NOT hidden`).Scan(&visible); queryErr != nil {
				t.Fatalf("inspect resumed publication: %v", queryErr)
			}
			if visible != 5001 {
				t.Fatalf("atomic generation switch exposed %d rows, want 5001", visible)
			}
			var analystStatus int
			var analystReason string
			if queryErr := database.QueryRowContext(ctx, `SELECT status,reason FROM partnerships.joint_bidders_2_active WHERE participant_bin_1='NEW' AND participant_bin_2='000001'`).Scan(&analystStatus, &analystReason); queryErr != nil || analystStatus != 3 || analystReason != "analyst-during-publication" {
				t.Fatalf("analyst workflow after publication = (%d,%q), %v", analystStatus, analystReason, queryErr)
			}
			var removedHistory int
			if queryErr := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM indicator_events event JOIN partnerships.joint_bidders_2_identity identity ON identity.id=event.indicator_id JOIN partnerships.joint_bidders_2_workflow workflow ON workflow.id=identity.id WHERE event.reason='removed-key' AND identity.participant_bin_1='OLD'`).Scan(&removedHistory); queryErr != nil || removedHistory != 1 {
				t.Fatalf("removed-key history resolution = %d, %v", removedHistory, queryErr)
			}
			var activeGeneration int64
			var activeThroughYear int32
			var runGeneration int64
			if queryErr := database.QueryRowContext(ctx, `
				SELECT request.active_serving_generation,request.active_serving_through_year,run.generation
				FROM partnerships.joint_bidders_recalculation_request request
				JOIN partnerships.joint_bidders_recalculation_runs run ON run.id=$1
				WHERE request.singleton
			`, run.ID).Scan(&activeGeneration, &activeThroughYear, &runGeneration); queryErr != nil {
				t.Fatalf("read atomic serving pointer: %v", queryErr)
			}
			if activeGeneration != runGeneration || activeThroughYear != 2016 {
				t.Fatalf("active serving pointer=(%d,%d), want (%d,2016)", activeGeneration, activeThroughYear, runGeneration)
			}
			if _, deleteErr := database.ExecContext(ctx, `
				DELETE FROM partnerships.joint_bidders_publication_progress WHERE run_id=$1
			`, run.ID); deleteErr == nil || !strings.Contains(deleteErr.Error(), "terminal run") {
				t.Fatalf("terminal publication progress delete error = %v", deleteErr)
			}
			return
		}
		if !publication.Progressed {
			t.Fatalf("resumed publication made no progress: %+v", publication)
		}
	}
	t.Fatal("bounded publication did not finish after resume")
}

func TestFrequentCobiddersProductionShapedSnapshotOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	resetMigrationIntegrationDatabase(t, ctx, database)
	provider := newMigrationIntegrationProvider(t, database)
	if _, upErr := provider.Up(ctx); upErr != nil {
		t.Fatalf("apply fresh migration chain: %v", upErr)
	}
	attestAndSeedJointBiddersCandidate(t, ctx, database)

	if _, err = database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_recalculation_runs
		SET through_year = 2025
		WHERE status = 'building';

		INSERT INTO contracts (id, trd_buy_id, fin_year, crdate, region_id)
		SELECT
			g,
			100000 + g,
			2016 + (g % 10),
			make_date(2016 + (g % 10), 1 + (g % 12), 1),
			1 + (g % 20)
		FROM generate_series(1, 1200) AS g;

		INSERT INTO tender_participants (id, trd_buy_id, supplier_id, supplier_bin)
		SELECT
			(g * 3) + member,
			100000 + g,
			member,
			'GROUP-' || lpad((g % 100)::text, 3, '0') || '-' || member
		FROM generate_series(1, 1200) AS g
		CROSS JOIN generate_series(1, 3) AS member;

		INSERT INTO contracts (id, trd_buy_id, fin_year, crdate, region_id)
		SELECT 20000 + tender, 999997 + tender, 2016, '2016-01-15', 7
		FROM generate_series(0, 2) AS tender;
		INSERT INTO tender_participants (id, trd_buy_id, supplier_id, supplier_bin)
		SELECT 100000 + (tender * 1000) + member, 999997 + tender, 100000 + member,
		       'HIGH-' || lpad(member::text, 3, '0')
		FROM generate_series(0, 2) AS tender
		CROSS JOIN generate_series(1, 20) AS member;
	`); err != nil {
		t.Fatalf("seed production-shaped source: %v", err)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("create pgx pool: %v", err)
	}
	t.Cleanup(pool.Close)
	queries := internaldb.New(pool)
	run, err := queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2025},
	)
	if err != nil {
		t.Fatalf("start production-shaped run: %v", err)
	}
	snapshot, err := prepareJointBiddersSnapshot(ctx, queries, run.ID)
	if err != nil {
		t.Fatalf("prepare production-shaped snapshot: %v", err)
	}
	if !snapshot.Ready || snapshot.MembershipCount != 3660 {
		t.Fatalf("production-shaped snapshot = %+v, want 3660 memberships", snapshot)
	}
	var maxSnapshotTenders int
	var maxSnapshotRows int64
	if err = database.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(tender_count),0),COALESCE(MAX(input_row_count),0)
		FROM partnerships.joint_bidders_snapshot_packets WHERE run_id=$1
	`, run.ID).Scan(&maxSnapshotTenders, &maxSnapshotRows); err != nil {
		t.Fatalf("inspect bounded snapshot packets: %v", err)
	}
	if maxSnapshotTenders > 500 || maxSnapshotRows > 20000 {
		t.Fatalf("snapshot packet bounds tenders=%d rows=%d", maxSnapshotTenders, maxSnapshotRows)
	}
	preflight, err := queries.PreflightJointBiddersRecalculation(ctx, run.ID)
	if err != nil || !preflight.Allowed {
		t.Fatalf("production-shaped capacity preflight = %+v, %v", preflight, err)
	}

	var plan string
	if err = database.QueryRowContext(ctx, `
		EXPLAIN (FORMAT JSON)
		SELECT trd_buy_id, supplier_bin, region_id
		FROM partnerships.joint_bidders_tender_membership_snapshot
		WHERE run_id = $1 AND year = 2016 AND month = 1
	`, run.ID).Scan(&plan); err != nil {
		t.Fatalf("explain bounded snapshot lookup: %v", err)
	}
	if !strings.Contains(plan, "joint_bidders_tender_membership_snapshot_pkey") &&
		!strings.Contains(plan, "joint_bidders_snapshot_supplier_batch_idx") &&
		!strings.Contains(plan, "joint_bidders_snapshot_tender_supplier_idx") {
		t.Fatalf("bounded snapshot lookup did not use a run/year/month index: %s", plan)
	}
	if err = database.QueryRowContext(ctx, `
		EXPLAIN (FORMAT JSON)
		SELECT DISTINCT trd_buy_id,supplier_bin,tender_region_id
		FROM partnerships.joint_bidders_tender_membership_snapshot
		WHERE run_id=$1 AND year=2016 AND month=1
		  AND supplier_bin=ANY(ARRAY['HIGH-001','HIGH-002','HIGH-003'])
		ORDER BY supplier_bin,trd_buy_id,tender_region_id
	`, run.ID).Scan(&plan); err != nil {
		t.Fatalf("explain candidate-supplier snapshot lookup: %v", err)
	}
	if !strings.Contains(plan, "joint_bidders_snapshot_supplier_batch_idx") &&
		!strings.Contains(plan, "joint_bidders_tender_membership_snapshot_pkey") &&
		!strings.Contains(plan, "joint_bidders_snapshot_tender_supplier_idx") {
		t.Fatalf("candidate-supplier lookup did not use a bounded batch index: %s", plan)
	}

	pair, err := processJointBiddersPairBatch(
		ctx,
		queries,
		internaldb.ProcessJointBiddersPairBatchParams{RunID: run.ID, Year: 2016, Month: 1},
	)
	if err != nil || !pair.Completed || pair.UpsertedCount == 0 {
		t.Fatalf("production-shaped pair packet = %+v, %v", pair, err)
	}
	var maxPairCandidates int64
	var maxPairInputs int64
	var persistedPairEdges int
	if err = database.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(candidate_count),0),COALESCE(MAX(input_row_count),0),
		       (SELECT COUNT(*) FROM partnerships.joint_bidders_pair_aggregates WHERE run_id=$1)
		FROM partnerships.joint_bidders_pair_packets_20260723010000 WHERE run_id=$1
	`, run.ID).Scan(&maxPairCandidates, &maxPairInputs, &persistedPairEdges); err != nil {
		t.Fatalf("inspect persisted pair packets: %v", err)
	}
	if maxPairCandidates > 50000 || maxPairInputs > 50000 || persistedPairEdges == 0 {
		t.Fatalf("pair packet bounds candidates=%d inputs=%d edges=%d", maxPairCandidates, maxPairInputs, persistedPairEdges)
	}
	preflight, err = queries.PreflightJointBiddersRecalculation(ctx, run.ID)
	if err != nil || !preflight.Allowed || preflight.TripleCandidates < 3420 {
		t.Fatalf("production-shaped compact post-pair preflight = %+v, %v", preflight, err)
	}
	var walBefore string
	var tempBefore int64
	if err = database.QueryRowContext(ctx, `SELECT pg_current_wal_lsn()::text,temp_bytes FROM pg_stat_database WHERE datname=current_database()`).Scan(&walBefore, &tempBefore); err != nil {
		t.Fatalf("read PG18 packet resource baseline: %v", err)
	}
	triple, err := processJointBiddersTripleBatch(ctx, queries, internaldb.ProcessJointBiddersTripleBatchParams{
		RunID: run.ID, Year: 2016, Month: 1,
	})
	if err != nil || !triple.Completed || triple.UpsertedCount == 0 {
		t.Fatalf("production-shaped triple packet = %+v, %v", triple, err)
	}
	var measuredWAL int64
	var measuredTemp int64
	var configuredWALBudget int64
	var configuredTempBudget int64
	if err = database.QueryRowContext(ctx, `
		SELECT pg_wal_lsn_diff(pg_current_wal_lsn(),$1::pg_lsn)::bigint,
		       GREATEST(db.temp_bytes-$2,0),
		       request.packet_fixed_overhead_bytes+COALESCE((SELECT SUM(output_row_count) FROM partnerships.joint_bidders_triple_packets_20260723010000 WHERE run_id=$3),0)*request.packet_wal_bytes_per_output_row,
		       request.packet_fixed_overhead_bytes+COALESCE((SELECT MAX(input_row_count) FROM partnerships.joint_bidders_triple_packets_20260723010000 WHERE run_id=$3),0)*request.packet_temp_bytes_per_input_row
		FROM pg_stat_database db CROSS JOIN partnerships.joint_bidders_recalculation_request request
		WHERE db.datname=current_database() AND request.singleton
	`, walBefore, tempBefore, run.ID).Scan(&measuredWAL, &measuredTemp, &configuredWALBudget, &configuredTempBudget); err != nil {
		t.Fatalf("measure PG18 packet resources: %v", err)
	}
	if measuredWAL > configuredWALBudget || measuredTemp > configuredTempBudget {
		t.Fatalf("PG18 conservative coefficients exceeded: WAL %d/%d temp %d/%d", measuredWAL, configuredWALBudget, measuredTemp, configuredTempBudget)
	}
	var highPackets int
	var totalCandidates int64
	var maxPacket int64
	var maxInputRows int64
	var rawAccumulatorExists bool
	var finalizeBatches int
	var maxFinalizeRows int64
	if err = database.QueryRowContext(ctx, `
		SELECT COUNT(*) FILTER (WHERE anchor_bin = 'HIGH-001'),
		       COALESCE(SUM(candidate_count) FILTER (WHERE anchor_bin LIKE 'HIGH-%'), 0),
		       COALESCE(MAX(candidate_count), 0),
		       COALESCE(MAX(input_row_count), 0),
		       to_regclass('partnerships.joint_bidders_triple_accumulator') IS NOT NULL,
		       (SELECT COUNT(*) FROM partnerships.joint_bidders_triple_finalize_batches
		        WHERE run_id=$1 AND year=2016 AND month=1),
		       (SELECT COALESCE(MAX(row_count),0) FROM partnerships.joint_bidders_triple_finalize_batches
		        WHERE run_id=$1 AND year=2016 AND month=1)
		FROM partnerships.joint_bidders_triple_packets_20260723010000
		WHERE run_id = $1 AND year = 2016 AND month = 1
	`, run.ID).Scan(&highPackets, &totalCandidates, &maxPacket, &maxInputRows, &rawAccumulatorExists, &finalizeBatches, &maxFinalizeRows); err != nil {
		t.Fatalf("inspect high-participant packets: %v", err)
	}
	if highPackets != 1 || totalCandidates != 3420 || maxPacket > 50000 || maxInputRows > 50000 || rawAccumulatorExists || finalizeBatches != 1 || maxFinalizeRows > 50000 {
		t.Fatalf("high-participant packets=%d candidates=%d max=%d input rows=%d raw accumulator=%t finalize batches=%d finalize max=%d", highPackets, totalCandidates, maxPacket, maxInputRows, rawAccumulatorExists, finalizeBatches, maxFinalizeRows)
	}
}

func TestFrequentCobiddersExactBoundsAndHighFanoutOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	defer database.Close()

	t.Run("one tender with 200 participants", func(t *testing.T) {
		resetMigrationIntegrationDatabase(t, ctx, database)
		provider := newMigrationIntegrationProvider(t, database)
		if _, upErr := provider.Up(ctx); upErr != nil {
			t.Fatalf("apply migrations: %v", upErr)
		}
		attestAndSeedJointBiddersCandidate(t, ctx, database)
		if _, seedErr := database.ExecContext(ctx, `
			UPDATE partnerships.joint_bidders_recalculation_runs SET through_year=2016,snapshot_completed_at=NOW() WHERE status='building';
			INSERT INTO partnerships.joint_bidders_tender_membership_snapshot(run_id,year,month,trd_buy_id,supplier_bin,region_id,tender_region_id)
			SELECT run.id,2016,1,900001,'P-'||lpad(member::text,3,'0'),1,1
			FROM partnerships.joint_bidders_recalculation_runs run CROSS JOIN generate_series(1,200) member WHERE run.status='building';
		`); seedErr != nil {
			t.Fatalf("seed 200-participant tender: %v", seedErr)
		}
		pool, poolErr := pgxpool.New(ctx, dsn)
		if poolErr != nil {
			t.Fatalf("create pool: %v", poolErr)
		}
		defer pool.Close()
		queries := internaldb.New(pool)
		run, runErr := queries.StartOrResumeJointBiddersRecalculation(ctx, internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016})
		if runErr != nil {
			t.Fatalf("load run: %v", runErr)
		}
		packet, packetErr := queries.ProcessJointBiddersPairBatch(ctx, internaldb.ProcessJointBiddersPairBatchParams{RunID: run.ID, Year: 2016, Month: 1})
		if packetErr != nil || packet.ProcessedCandidates != 19900 {
			t.Fatalf("200-participant packet = %+v, %v; want 19,900", packet, packetErr)
		}
		var tenders, candidates int64
		if queryErr := database.QueryRowContext(ctx, `SELECT COUNT(*),SUM(candidate_count) FROM partnerships.joint_bidders_pair_packets_20260723010000 WHERE run_id=$1 AND year=2016 AND month=1`, run.ID).Scan(&tenders, &candidates); queryErr != nil || tenders != 1 || candidates != 19900 {
			t.Fatalf("one-tender metadata = (%d,%d), %v", tenders, candidates, queryErr)
		}
		var plan string
		if queryErr := database.QueryRowContext(ctx, `EXPLAIN(FORMAT JSON) SELECT snapshot.trd_buy_id FROM partnerships.joint_bidders_tender_membership_snapshot snapshot WHERE snapshot.run_id=$1 AND snapshot.year=2016 AND snapshot.month=1 AND snapshot.trd_buy_id>0 ORDER BY snapshot.trd_buy_id,snapshot.supplier_bin LIMIT 1`, run.ID).Scan(&plan); queryErr != nil || !strings.Contains(plan, "joint_bidders_snapshot_tender_supplier_idx") || !strings.Contains(plan, "Limit") {
			t.Fatalf("one-tender selector plan = %s, %v", plan, queryErr)
		}
	})

	t.Run("supplier fanout above 50000 is keyset subranged", func(t *testing.T) {
		resetMigrationIntegrationDatabase(t, ctx, database)
		provider := newMigrationIntegrationProvider(t, database)
		if _, upErr := provider.Up(ctx); upErr != nil {
			t.Fatalf("apply migrations: %v", upErr)
		}
		attestAndSeedJointBiddersCandidate(t, ctx, database)
		if _, seedErr := database.ExecContext(ctx, `
			UPDATE partnerships.joint_bidders_recalculation_runs SET through_year=2016,snapshot_completed_at=NOW() WHERE status='building';
			ALTER TABLE partnerships.joint_bidders_tender_membership_snapshot DISABLE TRIGGER joint_bidders_snapshot_immutable_trigger;
			INSERT INTO partnerships.joint_bidders_tender_membership_snapshot(run_id,year,month,trd_buy_id,supplier_bin,region_id,tender_region_id)
			SELECT run.id,2016,1,tender,supplier,1,1 FROM partnerships.joint_bidders_recalculation_runs run
			CROSS JOIN generate_series(1,50001) tender CROSS JOIN unnest(ARRAY['A','B','C']) AS suppliers(supplier) WHERE run.status='building';
			ALTER TABLE partnerships.joint_bidders_tender_membership_snapshot ENABLE TRIGGER joint_bidders_snapshot_immutable_trigger;
			INSERT INTO partnerships.joint_bidders_supplier_totals(run_id,year,month,scope,supplier_bin,total_tenders)
			SELECT run.id,2016,1,3,supplier,50001 FROM partnerships.joint_bidders_recalculation_runs run CROSS JOIN unnest(ARRAY['A','B','C']) AS suppliers(supplier) WHERE run.status='building';
			INSERT INTO partnerships.joint_bidders_triple_anchor_edges(run_id,year,month,anchor_bin,neighbor_bin,joint_tender_count,anchor_total,anchor_percentage)
			SELECT run.id,2016,1,'A',neighbor,50001,50001,100 FROM partnerships.joint_bidders_recalculation_runs run CROSS JOIN unnest(ARRAY['B','C']) AS neighbors(neighbor) WHERE run.status='building';
			INSERT INTO partnerships.joint_bidders_triple_batch_progress(run_id,year,month)
			SELECT run.id,2016,1 FROM partnerships.joint_bidders_recalculation_runs run WHERE run.status='building';
		`); seedErr != nil {
			t.Fatalf("seed high-fanout memberships: %v", seedErr)
		}
		pool, poolErr := pgxpool.New(ctx, dsn)
		if poolErr != nil {
			t.Fatalf("create pool: %v", poolErr)
		}
		defer pool.Close()
		queries := internaldb.New(pool)
		run, runErr := queries.StartOrResumeJointBiddersRecalculation(ctx, internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016})
		if runErr != nil {
			t.Fatalf("load run: %v", runErr)
		}
		first, firstErr := queries.ProcessJointBiddersTripleBatch(ctx, internaldb.ProcessJointBiddersTripleBatchParams{RunID: run.ID, Year: 2016, Month: 1})
		if firstErr != nil || first.ProcessedCandidates != 50000 || first.UpsertedCount != 0 {
			t.Fatalf("first high-fanout subrange = %+v, %v", first, firstErr)
		}
		second, secondErr := queries.ProcessJointBiddersTripleBatch(ctx, internaldb.ProcessJointBiddersTripleBatchParams{RunID: run.ID, Year: 2016, Month: 1})
		if secondErr != nil || second.ProcessedCandidates < 1 || second.UpsertedCount != 1 {
			t.Fatalf("final high-fanout subrange = %+v, %v", second, secondErr)
		}
		var jointCount int
		if queryErr := database.QueryRowContext(ctx, `SELECT joint_tender_count FROM partnerships.joint_bidders_3_shadow WHERE run_id=$1 AND participant_bin_1='A' AND participant_bin_2='B' AND participant_bin_3='C'`, run.ID).Scan(&jointCount); queryErr != nil || jointCount != 50001 {
			t.Fatalf("high-volume supplier semantics = %d, %v; want 50001", jointCount, queryErr)
		}
		var plan string
		if queryErr := database.QueryRowContext(ctx, `EXPLAIN(FORMAT JSON) SELECT first_edge.neighbor_bin,second_edge.neighbor_bin FROM partnerships.joint_bidders_triple_anchor_edges first_edge JOIN partnerships.joint_bidders_triple_anchor_edges second_edge ON second_edge.run_id=first_edge.run_id AND second_edge.year=first_edge.year AND second_edge.month=first_edge.month AND second_edge.anchor_bin=first_edge.anchor_bin AND second_edge.neighbor_bin>first_edge.neighbor_bin WHERE first_edge.run_id=$1 AND first_edge.year=2016 AND first_edge.month=1 AND first_edge.anchor_bin='A' ORDER BY first_edge.neighbor_bin,second_edge.neighbor_bin LIMIT 1`, run.ID).Scan(&plan); queryErr != nil || !strings.Contains(plan, "joint_bidders_triple_anchor_edges_pkey") || !strings.Contains(plan, "Limit") {
			t.Fatalf("one-anchor selector plan = %s, %v", plan, queryErr)
		}
	})
}

func TestFrequentCobiddersPairWindowAndFinalizePacketsOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Minute)
	defer cancel()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	t.Run("bounded indexed tender window reduces transaction count", func(t *testing.T) {
		resetMigrationIntegrationDatabase(t, ctx, database)
		provider := newMigrationIntegrationProvider(t, database)
		if _, upErr := provider.Up(ctx); upErr != nil {
			t.Fatalf("apply migrations: %v", upErr)
		}
		attestAndSeedJointBiddersCandidate(t, ctx, database)
		if _, seedErr := database.ExecContext(ctx, `
			UPDATE partnerships.joint_bidders_recalculation_runs SET through_year=2016,snapshot_completed_at=NOW() WHERE status='building';
			INSERT INTO partnerships.joint_bidders_tender_membership_snapshot(run_id,year,month,trd_buy_id,supplier_bin,region_id,tender_region_id)
			SELECT run.id,2016,1,tender,supplier,1,1 FROM partnerships.joint_bidders_recalculation_runs run
			CROSS JOIN generate_series(1,1024) tender CROSS JOIN unnest(ARRAY['A','B']) supplier WHERE run.status='building';
		`); seedErr != nil {
			t.Fatalf("seed tender-window benchmark: %v", seedErr)
		}
		pool, poolErr := pgxpool.New(ctx, dsn)
		if poolErr != nil {
			t.Fatalf("create pool: %v", poolErr)
		}
		defer pool.Close()
		queries := internaldb.New(pool)
		run, runErr := queries.StartOrResumeJointBiddersRecalculation(ctx, internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016})
		if runErr != nil {
			t.Fatalf("load benchmark run: %v", runErr)
		}
		transactions := 0
		for ; transactions < 32; transactions++ {
			row, processErr := queries.ProcessJointBiddersPairBatch(ctx, internaldb.ProcessJointBiddersPairBatchParams{RunID: run.ID, Year: 2016, Month: 1})
			if processErr != nil {
				t.Fatalf("process benchmark transaction %d: %v", transactions+1, processErr)
			}
			if row.Completed {
				transactions++
				break
			}
		}
		var packets int
		if queryErr := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM partnerships.joint_bidders_pair_packets_20260723010000 WHERE run_id=$1`, run.ID).Scan(&packets); queryErr != nil {
			t.Fatalf("inspect benchmark packets: %v", queryErr)
		}
		if packets != 1024 || transactions > 16 {
			t.Fatalf("bounded window benchmark packets=%d transactions=%d; want 1024 and <=16", packets, transactions)
		}
		productionTransactions := (3629932 + 127) / 128
		t.Logf("pair intake benchmark: 1,024 tenders in %d transactions; production lower-bound projection %d transactions instead of 3,629,932 one-tender transactions", transactions, productionTransactions)
	})

	t.Run("more than 50000 pair and anchor outputs finalize incrementally", func(t *testing.T) {
		resetMigrationIntegrationDatabase(t, ctx, database)
		provider := newMigrationIntegrationProvider(t, database)
		if _, upErr := provider.Up(ctx); upErr != nil {
			t.Fatalf("apply migrations: %v", upErr)
		}
		attestAndSeedJointBiddersCandidate(t, ctx, database)
		if _, seedErr := database.ExecContext(ctx, `
			UPDATE partnerships.joint_bidders_recalculation_runs SET through_year=2016,snapshot_completed_at=NOW() WHERE status='building';
			INSERT INTO partnerships.joint_bidders_pair_aggregates(run_id,year,month,scope,participant_bin_1,participant_bin_2,joint_tender_count,region_counts)
			SELECT run.id,2016,1,scope,'A','B-'||lpad(key::text,6,'0'),3,'{"1":3}'::jsonb
			FROM partnerships.joint_bidders_recalculation_runs run CROSS JOIN generate_series(1,50001) key CROSS JOIN generate_series(2,3) scope WHERE run.status='building';
			INSERT INTO partnerships.joint_bidders_supplier_totals(run_id,year,month,scope,supplier_bin,total_tenders)
			SELECT run.id,2016,1,scope,supplier,3 FROM partnerships.joint_bidders_recalculation_runs run CROSS JOIN generate_series(2,3) scope
			CROSS JOIN LATERAL(SELECT 'A' supplier UNION ALL SELECT 'B-'||lpad(key::text,6,'0') FROM generate_series(1,50001) key) suppliers
			WHERE run.status='building';
		`); seedErr != nil {
			t.Fatalf("seed large pair finalization fixture: %v", seedErr)
		}
		pool, poolErr := pgxpool.New(ctx, dsn)
		if poolErr != nil {
			t.Fatalf("create pool: %v", poolErr)
		}
		defer pool.Close()
		queries := internaldb.New(pool)
		run, runErr := queries.StartOrResumeJointBiddersRecalculation(ctx, internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016})
		if runErr != nil {
			t.Fatalf("load large-finalization run: %v", runErr)
		}
		transactions := 0
		for ; transactions < 32; transactions++ {
			row, processErr := queries.ProcessJointBiddersPairBatch(ctx, internaldb.ProcessJointBiddersPairBatchParams{RunID: run.ID, Year: 2016, Month: 1})
			if processErr != nil {
				t.Fatalf("process finalization packet %d: %v", transactions+1, processErr)
			}
			if row.Completed {
				transactions++
				break
			}
		}
		var pairRows, anchorRows int64
		var maxAggregateAndOutput int64
		if queryErr := database.QueryRowContext(ctx, `
			SELECT finalize.pair_row_count,finalize.anchor_row_count,
			       (SELECT MAX(aggregate_key_count+output_key_count) FROM partnerships.joint_bidders_pair_finalize_batches WHERE run_id=finalize.run_id)
			FROM partnerships.joint_bidders_pair_finalize finalize WHERE finalize.run_id=$1 AND finalize.year=2016 AND finalize.month=1
		`, run.ID).Scan(&pairRows, &anchorRows, &maxAggregateAndOutput); queryErr != nil {
			t.Fatalf("inspect incremental pair finalization: %v", queryErr)
		}
		if pairRows != 50001 || anchorRows != 100002 || maxAggregateAndOutput > 50000 || transactions > 16 {
			t.Fatalf("incremental finalization pairs=%d anchors=%d max packet keys=%d transactions=%d", pairRows, anchorRows, maxAggregateAndOutput, transactions)
		}
	})
}

func TestFrequentCobiddersMultiMillionCompactPacketAndResourceGatesOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	resetMigrationIntegrationDatabase(t, ctx, database)
	provider := newMigrationIntegrationProvider(t, database)
	if _, upErr := provider.Up(ctx); upErr != nil {
		t.Fatalf("apply fresh migration chain: %v", upErr)
	}
	attestAndSeedJointBiddersCandidate(t, ctx, database)
	if _, err = database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_recalculation_runs
		SET through_year=2016,snapshot_completed_at=NOW(),snapshot_checksum=0
		WHERE status='building';
		INSERT INTO partnerships.joint_bidders_triple_anchor_edges (
		  run_id,year,month,anchor_bin,neighbor_bin,joint_tender_count,
		  anchor_total,anchor_percentage
		)
		SELECT run.id,2016,1,'ANCHOR','N-'||lpad(edge::text,4,'0'),3,3,100
		FROM partnerships.joint_bidders_recalculation_runs run
		CROSS JOIN generate_series(1,2001) edge
		WHERE run.status='building';
		INSERT INTO partnerships.joint_bidders_supplier_totals(run_id,year,month,scope,supplier_bin,total_tenders)
		SELECT run.id,2016,1,3,supplier_bin,1 FROM partnerships.joint_bidders_recalculation_runs run
		CROSS JOIN LATERAL(SELECT 'ANCHOR' supplier_bin UNION ALL SELECT 'N-'||lpad(edge::text,4,'0') FROM generate_series(1,2001) edge) suppliers
		WHERE run.status='building';
		INSERT INTO partnerships.joint_bidders_triple_batch_progress(run_id,year,month)
		SELECT run.id,2016,1 FROM partnerships.joint_bidders_recalculation_runs run WHERE run.status='building';
	`); err != nil {
		t.Fatalf("seed multi-million compact candidate fixture: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("create pgx pool: %v", err)
	}
	t.Cleanup(pool.Close)
	queries := internaldb.New(pool)
	run, err := queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	)
	if err != nil {
		t.Fatalf("load multi-million run: %v", err)
	}
	preflight, err := queries.PreflightJointBiddersRecalculation(ctx, run.ID)
	if err != nil || !preflight.Allowed || preflight.TripleCandidates != 2001000 ||
		preflight.EstimatedStagingBytes >= 134217728 {
		t.Fatalf("compact multi-million preflight = %+v, %v", preflight, err)
	}
	packet, err := queries.ProcessJointBiddersTripleBatch(
		ctx,
		internaldb.ProcessJointBiddersTripleBatchParams{RunID: run.ID, Year: 2016, Month: 1},
	)
	if err != nil || packet.Completed || packet.ProcessedCandidates != 50000 {
		t.Fatalf("first bounded compact packet = %+v, %v", packet, err)
	}
	cancelledCtx, cancelPacket := context.WithCancel(ctx)
	cancelPacket()
	if _, cancelErr := queries.ProcessJointBiddersTripleBatch(
		cancelledCtx,
		internaldb.ProcessJointBiddersTripleBatchParams{RunID: run.ID, Year: 2016, Month: 1},
	); !errors.Is(cancelErr, context.Canceled) {
		t.Fatalf("canceled compact packet error = %v", cancelErr)
	}
	var packetCount int
	var stagedRows int
	if err = database.QueryRowContext(ctx, `
		SELECT (SELECT COUNT(*) FROM partnerships.joint_bidders_triple_packets_20260723010000 WHERE run_id=$1),
		       (SELECT COUNT(*) FROM partnerships.joint_bidders_3_shadow WHERE run_id=$1)
	`, run.ID).Scan(&packetCount, &stagedRows); err != nil {
		t.Fatalf("inspect compact cancellation state: %v", err)
	}
	if packetCount != 1 || stagedRows != 0 {
		t.Fatalf("compact cancellation retained packets=%d shadow rows=%d", packetCount, stagedRows)
	}
	if _, tamperErr := database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_triple_packets_20260723010000 SET candidate_checksum=0 WHERE run_id=$1
	`, run.ID); tamperErr == nil || !strings.Contains(tamperErr.Error(), "immutable") {
		t.Fatalf("packet checksum immutability error = %v", tamperErr)
	}
	resourceGates := []struct{ name, column string }{
		{name: "temp", column: "packet_temp_capacity_bytes"},
		{name: "wal", column: "packet_wal_capacity_bytes"},
		{name: "capacity", column: "staging_capacity_bytes"},
	}
	for _, gate := range resourceGates {
		if _, err = database.ExecContext(ctx, fmt.Sprintf(
			"UPDATE partnerships.joint_bidders_recalculation_request SET %s=1024 WHERE singleton", gate.column,
		)); err != nil {
			t.Fatalf("set %s gate: %v", gate.name, err)
		}
		blocked, gateErr := queries.PreflightJointBiddersRecalculation(ctx, run.ID)
		if gateErr != nil || blocked.Allowed || !strings.Contains(strings.ToLower(blocked.Reason), gate.name) {
			t.Fatalf("%s gate = %+v, %v", gate.name, blocked, gateErr)
		}
		packetGate, packetGateErr := queries.CheckJointBiddersPacketCapacity(ctx, run.ID)
		if packetGateErr != nil || packetGate.Allowed || !strings.Contains(strings.ToLower(packetGate.Reason), gate.name) {
			t.Fatalf("%s per-packet gate = %+v, %v", gate.name, packetGate, packetGateErr)
		}
		restoreValue := "NULL"
		if gate.name == "capacity" {
			restoreValue = "322122547200"
		}
		if _, restoreErr := database.ExecContext(ctx, fmt.Sprintf(
			"UPDATE partnerships.joint_bidders_recalculation_request SET %s=%s WHERE singleton",
			gate.column, restoreValue,
		)); restoreErr != nil {
			t.Fatalf("restore %s gate: %v", gate.name, restoreErr)
		}
	}
}

func TestJointBidderIdentityHistoryAndEventArityUpgradeOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	defer database.Close()
	resetMigrationIntegrationDatabase(t, ctx, database)
	provider := newMigrationIntegrationProvider(t, database)
	if _, err = provider.UpTo(ctx, migrationPublicationVersion); err != nil {
		t.Fatalf("apply migrations through publication layout: %v", err)
	}
	if _, err = database.ExecContext(ctx, `
		INSERT INTO partnerships.joint_bidders_2_identity(id,participant_bin_1,participant_bin_2,year,month)
		VALUES(9901,'COLLIDE-A','COLLIDE-B',2016,1),(9902,'PAIR-A','PAIR-B',2016,1);
		INSERT INTO partnerships.joint_bidders_3_identity(id,participant_bin_1,participant_bin_2,participant_bin_3,year,month)
		VALUES(9901,'COLLIDE-A','COLLIDE-B','COLLIDE-C',2016,1),(9903,'TRIPLE-A','TRIPLE-B','TRIPLE-C',2016,1);
		INSERT INTO partnerships.joint_bidders_2_years(id,generation,participant_bin_1,participant_bin_2,year,month,created_at)
		VALUES(9901,7,'COLLIDE-A','COLLIDE-B',2016,1,'2020-01-01T00:00:00Z'),
		      (9901,8,'COLLIDE-A','COLLIDE-B',2016,1,'2017-01-01T00:00:00Z');
		INSERT INTO partnerships.joint_bidders_3_years(id,generation,participant_bin_1,participant_bin_2,participant_bin_3,year,month,created_at)
		VALUES(9901,7,'COLLIDE-A','COLLIDE-B','COLLIDE-C',2016,1,'2021-01-01T00:00:00Z'),
		      (9901,8,'COLLIDE-A','COLLIDE-B','COLLIDE-C',2016,1,'2018-01-01T00:00:00Z');
		INSERT INTO indicator_events(indicator,indicator_id,status,login)
		VALUES(7,9901,2,'ambiguous'),(7,9902,2,'pair'),(7,9903,2,'triple');
	`); err != nil {
		t.Fatalf("seed colliding identity history: %v", err)
	}
	if _, err = provider.ApplyVersion(ctx, migrationJointBidderLatest, true); err == nil ||
		!strings.Contains(err.Error(), "ambiguous=1, missing=0") {
		t.Fatalf("ambiguous event migration error = %v", err)
	}
	if _, err = database.ExecContext(ctx, `DELETE FROM indicator_events WHERE login='ambiguous'`); err != nil {
		t.Fatalf("remove audited ambiguous fixture: %v", err)
	}
	if _, err = provider.ApplyVersion(ctx, migrationJointBidderLatest, true); err != nil {
		t.Fatalf("apply stable workflow migration after resolving ambiguity: %v", err)
	}

	var pairCreatedAt, tripleCreatedAt time.Time
	if err = database.QueryRowContext(ctx, `
		SELECT pair.created_at,triple.created_at
		FROM partnerships.joint_bidders_2_identity pair
		JOIN partnerships.joint_bidders_3_identity triple USING(id)
		WHERE pair.id=9901
	`).Scan(&pairCreatedAt, &tripleCreatedAt); err != nil {
		t.Fatalf("read stable identity timestamps: %v", err)
	}
	if !pairCreatedAt.Equal(time.Date(2017, 1, 1, 0, 0, 0, 0, time.UTC)) ||
		!tripleCreatedAt.Equal(time.Date(2018, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("stable identity timestamps = (%s,%s), want historical minima", pairCreatedAt, tripleCreatedAt)
	}

	rows, err := database.QueryContext(ctx, `
		SELECT event.indicator_id,event.joint_bidder_arity,report.resolution
		FROM indicator_events event
		JOIN partnerships.joint_bidders_event_arity_backfill_report report ON report.event_id=event.id
		WHERE event.indicator=7 ORDER BY event.indicator_id
	`)
	if err != nil {
		t.Fatalf("read event arity report: %v", err)
	}
	defer rows.Close()
	type result struct {
		id         int64
		arity      sql.NullInt16
		resolution string
	}
	var got []result
	for rows.Next() {
		var value result
		if err = rows.Scan(&value.id, &value.arity, &value.resolution); err != nil {
			t.Fatalf("scan event arity report: %v", err)
		}
		got = append(got, value)
	}
	if err = rows.Err(); err != nil {
		t.Fatalf("iterate event arity report: %v", err)
	}
	if len(got) != 2 || got[0].id != 9902 || got[0].arity.Int16 != 2 || got[0].resolution != "pair" ||
		got[1].id != 9903 || got[1].arity.Int16 != 3 || got[1].resolution != "triple" {
		t.Fatalf("event arity backfill = %+v", got)
	}
	if _, err = database.ExecContext(ctx, `
		INSERT INTO indicator_events(indicator,indicator_id,joint_bidder_arity,status,login)
		VALUES(7,9901,2,2,'pair-old'),(7,9901,3,2,'triple-latest'),(7,9901,2,3,'pair-latest')
	`); err != nil {
		t.Fatalf("seed colliding admin activity: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open admin activity pool: %v", err)
	}
	defer pool.Close()
	actions, err := internaldb.New(pool).GetAdminRecentUserActions(ctx, internaldb.GetAdminRecentUserActionsParams{
		LimitCount:  100,
		OffsetCount: 0,
	})
	if err != nil {
		t.Fatalf("query admin activity: %v", err)
	}
	latestByArity := map[int16]int{}
	for _, action := range actions {
		if action.IndicatorID == 9901 && action.IsLatest && action.JointBidderArity != nil {
			latestByArity[*action.JointBidderArity]++
		}
	}
	if latestByArity[2] != 1 || latestByArity[3] != 1 {
		t.Fatalf("latest colliding admin actions by arity = %+v", latestByArity)
	}
	var duplicateResolutions int
	if err = database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM indicator_events event
		WHERE event.indicator=7 AND
		 ((event.joint_bidder_arity=2 AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_2_identity pair WHERE pair.id=event.indicator_id))::integer+
		  (event.joint_bidder_arity=3 AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_3_identity triple WHERE triple.id=event.indicator_id))::integer)>1
	`).Scan(&duplicateResolutions); err != nil || duplicateResolutions != 0 {
		t.Fatalf("events resolving to both identities = %d, %v", duplicateResolutions, err)
	}
}

func TestJointBidderCapacityOverridesAndPairResourceModelOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	defer database.Close()
	resetMigrationIntegrationDatabase(t, ctx, database)
	provider := newMigrationIntegrationProvider(t, database)
	if _, err = provider.Up(ctx); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	for _, override := range []struct{ name, assignment string }{
		{name: "temp", assignment: "packet_temp_capacity_bytes=1,packet_wal_capacity_bytes=NULL"},
		{name: "wal", assignment: "packet_temp_capacity_bytes=NULL,packet_wal_capacity_bytes=1"},
	} {
		t.Run(override.name+" override rejection", func(t *testing.T) {
			if _, updateErr := database.ExecContext(ctx, "UPDATE partnerships.joint_bidders_recalculation_request SET "+override.assignment+" WHERE singleton"); updateErr != nil {
				t.Fatalf("set %s override: %v", override.name, updateErr)
			}
			var attested bool
			var attestedAt sql.NullTime
			if queryErr := database.QueryRowContext(ctx, `SELECT partnerships.attest_joint_bidders_capacity(),capacity_attested_at FROM partnerships.joint_bidders_recalculation_request WHERE singleton`).Scan(&attested, &attestedAt); queryErr != nil {
				t.Fatalf("attest %s override: %v", override.name, queryErr)
			}
			if attested || attestedAt.Valid {
				t.Fatalf("%s override attestation = %t at %v, want rejected and cleared", override.name, attested, attestedAt)
			}
		})
	}
	if _, err = database.ExecContext(ctx, `UPDATE partnerships.joint_bidders_recalculation_request SET packet_temp_capacity_bytes=NULL,packet_wal_capacity_bytes=NULL WHERE singleton`); err != nil {
		t.Fatalf("clear resource overrides: %v", err)
	}
	attestAndSeedJointBiddersCandidate(t, ctx, database)
	if _, err = database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_recalculation_runs SET snapshot_completed_at=NOW(),through_year=2016 WHERE status='building';
		INSERT INTO partnerships.joint_bidders_tender_membership_snapshot(run_id,year,month,trd_buy_id,supplier_bin,region_id,tender_region_id)
		SELECT run.id,2016,1,tender.id,'PAIR-'||tender.id||'-'||lpad(member::text,3,'0'),1,1
		FROM partnerships.joint_bidders_recalculation_runs run
		CROSS JOIN (VALUES(910001,200),(910002,200),(910003,143)) tender(id,members)
		CROSS JOIN LATERAL generate_series(1,tender.members) member
		WHERE run.status='building';
	`); err != nil {
		t.Fatalf("seed near-50000 pair candidates: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("create pgx pool: %v", err)
	}
	defer pool.Close()
	queries := internaldb.New(pool)
	var runID int64
	if err = database.QueryRowContext(ctx, `SELECT id FROM partnerships.joint_bidders_recalculation_runs WHERE status='building'`).Scan(&runID); err != nil {
		t.Fatalf("read pair resource run: %v", err)
	}
	var walBefore string
	var tempBefore int64
	if err = database.QueryRowContext(ctx, `SELECT pg_current_wal_lsn()::text,temp_bytes FROM pg_stat_database WHERE datname=current_database()`).Scan(&walBefore, &tempBefore); err != nil {
		t.Fatalf("read pair resource baseline: %v", err)
	}
	packet, err := queries.ProcessJointBiddersPairBatch(ctx, internaldb.ProcessJointBiddersPairBatchParams{RunID: runID, Year: 2016, Month: 1})
	if err != nil {
		t.Fatalf("process near-50000 pair packet: %v", err)
	}
	if packet.ProcessedCandidates != 49953 {
		t.Fatalf("processed pair candidates = %d, want 49953", packet.ProcessedCandidates)
	}
	var candidates, outputs, measuredWAL, measuredTemp, walBudget, tempBudget int64
	if err = database.QueryRowContext(ctx, `
		SELECT SUM(packet.candidate_count),SUM(packet.output_row_count),
		 pg_wal_lsn_diff(pg_current_wal_lsn(),$2::pg_lsn)::bigint,GREATEST(db.temp_bytes-$3,0),
		 request.packet_fixed_overhead_bytes+100000*request.packet_wal_bytes_per_output_row,
		 request.packet_fixed_overhead_bytes+LEAST(request.packet_input_row_limit,50000)*2*request.packet_temp_bytes_per_input_row
		FROM partnerships.joint_bidders_pair_packets_20260723010000 packet
		CROSS JOIN pg_stat_database db CROSS JOIN partnerships.joint_bidders_recalculation_request request
		WHERE packet.run_id=$1 AND db.datname=current_database() AND request.singleton
		GROUP BY db.temp_bytes,request.packet_fixed_overhead_bytes,request.packet_wal_bytes_per_output_row,
		 request.packet_input_row_limit,request.packet_temp_bytes_per_input_row
	`, runID, walBefore, tempBefore).Scan(&candidates, &outputs, &measuredWAL, &measuredTemp, &walBudget, &tempBudget); err != nil {
		t.Fatalf("measure near-50000 pair resources: %v", err)
	}
	if candidates != 49953 || outputs != 99906 {
		t.Fatalf("pair packet metadata candidates=%d outputs=%d, want 49953/99906", candidates, outputs)
	}
	if measuredWAL > walBudget || measuredTemp > tempBudget {
		t.Fatalf("pair packet resources exceeded model: WAL %d/%d temp %d/%d", measuredWAL, walBudget, measuredTemp, tempBudget)
	}
}

func TestFrequentCobiddersRunLifecycleOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	resetMigrationIntegrationDatabase(t, ctx, database)
	provider := newMigrationIntegrationProvider(t, database)
	if _, upErr := provider.Up(ctx); upErr != nil {
		t.Fatalf("apply fresh migration chain: %v", upErr)
	}
	attestAndSeedJointBiddersCandidate(t, ctx, database)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("create pgx pool: %v", err)
	}
	t.Cleanup(pool.Close)
	queries := internaldb.New(pool)
	if _, err = database.ExecContext(ctx, `
		UPDATE partnerships.joint_bidders_recalculation_runs
		SET through_year = 2016
		WHERE status = 'building'
	`); err != nil {
		t.Fatalf("bound lifecycle seed run: %v", err)
	}

	run, err := queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	)
	if err != nil {
		t.Fatalf("start lifecycle run: %v", err)
	}
	if _, err = prepareJointBiddersSnapshot(ctx, queries, run.ID); err != nil {
		t.Fatalf("prepare lifecycle snapshot: %v", err)
	}
	outOfRange, err := queries.ProcessJointBiddersPairBatch(
		ctx,
		internaldb.ProcessJointBiddersPairBatchParams{RunID: run.ID, Year: 2017, Month: 1},
	)
	if err != nil {
		t.Fatalf("reject out-of-range batch: %v", err)
	}
	if outOfRange.Completed {
		t.Fatal("out-of-range batch was recorded")
	}

	failed, err := queries.MarkJointBiddersRecalculationFailed(
		ctx,
		internaldb.MarkJointBiddersRecalculationFailedParams{RunID: run.ID, FailureReason: "fixture failure"},
	)
	if err != nil || !failed {
		t.Fatalf("mark lifecycle run failed = %t, %v", failed, err)
	}
	aborted, err := queries.AbortJointBiddersRecalculation(
		ctx,
		internaldb.AbortJointBiddersRecalculationParams{RunID: run.ID, Reason: "operator abort"},
	)
	if err != nil || !aborted {
		t.Fatalf("abort lifecycle run = %t, %v", aborted, err)
	}
	gatedRun, err := queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	)
	if err != nil || gatedRun.ShouldRun {
		t.Fatalf("unattested replacement gate = %+v, %v", gatedRun, err)
	}
	attested, err := queries.AttestJointBiddersCapacity(ctx)
	if err != nil || !attested {
		t.Fatalf("attest replacement capacity = %t, %v", attested, err)
	}
	newRun, err := queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	)
	if err != nil {
		t.Fatalf("start replacement run: %v", err)
	}
	if !newRun.ShouldRun || newRun.ID == 0 || newRun.ID == run.ID {
		t.Fatalf("aborted run replacement = %+v, original ID %d", newRun, run.ID)
	}
	var replacementGeneration int64
	if err = database.QueryRowContext(ctx, `
		SELECT generation FROM partnerships.joint_bidders_recalculation_runs WHERE id=$1
	`, newRun.ID).Scan(&replacementGeneration); err != nil {
		t.Fatalf("read replacement generation: %v", err)
	}
	if replacementGeneration <= 1 {
		t.Fatalf("replacement generation = %d, want > 1", replacementGeneration)
	}

	var invalidBatches int
	if err = database.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM partnerships.joint_bidders_recalculation_batches
		WHERE run_id = $1 AND year > 2016
	`, run.ID).Scan(&invalidBatches); err != nil {
		t.Fatalf("inspect out-of-range batches: %v", err)
	}
	if invalidBatches != 0 {
		t.Fatalf("recorded %d out-of-range batches", invalidBatches)
	}
}

func TestAnalyticsAndJointBiddersShareAdvisorySynchronizationOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	resetMigrationIntegrationDatabase(t, ctx, database)
	provider := newMigrationIntegrationProvider(t, database)
	if _, upErr := provider.Up(ctx); upErr != nil {
		t.Fatalf("apply fresh migration chain: %v", upErr)
	}
	attestAndSeedJointBiddersCandidate(t, ctx, database)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("create pgx pool: %v", err)
	}
	t.Cleanup(pool.Close)
	queries := internaldb.New(pool)
	seeded, err := queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	)
	if err != nil {
		t.Fatalf("load seeded run: %v", err)
	}
	aborted, err := queries.AbortJointBiddersRecalculation(
		ctx,
		internaldb.AbortJointBiddersRecalculationParams{RunID: seeded.ID, Reason: "synchronization fixture"},
	)
	if err != nil || !aborted {
		t.Fatalf("abort seeded run = %t, %v", aborted, err)
	}
	attested, err := queries.AttestJointBiddersCapacity(ctx)
	if err != nil || !attested {
		t.Fatalf("attest synchronization replacement = %t, %v", attested, err)
	}
	if _, err = queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	); err != nil {
		t.Fatalf("start synchronization replacement: %v", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin analytics synchronization transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	ready, err := internaldb.New(tx).GuardAnalyticsAgainstJointBiddersRecalculation(ctx)
	if err != nil || ready {
		t.Fatalf("analytics synchronization guard with replacement building = %t, %v", ready, err)
	}

	blockedCtx, blockedCancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer blockedCancel()
	_, blockedErr := queries.StartOrResumeJointBiddersRecalculation(
		blockedCtx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	)
	if blockedErr == nil {
		t.Fatal("joint-bidder run start bypassed the analytics transaction advisory lock")
	}
	if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
		t.Fatalf("release analytics synchronization transaction: %v", rollbackErr)
	}
	if _, err = queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		internaldb.StartOrResumeJointBiddersRecalculationParams{TargetThreshold: 70, ThroughYear: 2016},
	); err != nil {
		t.Fatalf("start joint-bidder run after analytics transaction: %v", err)
	}
}

func attestAndSeedJointBiddersCandidate(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()
	var attested bool
	if err := database.QueryRowContext(ctx, `SELECT partnerships.attest_joint_bidders_capacity()`).Scan(&attested); err != nil || !attested {
		t.Fatalf("attest joint-bidder fixture capacity = %t, %v", attested, err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO partnerships.joint_bidders_recalculation_runs(generation,target_threshold,through_year)
		SELECT requested_generation,70,2016 FROM partnerships.joint_bidders_recalculation_request WHERE singleton
		ON CONFLICT(generation) DO NOTHING
	`); err != nil {
		t.Fatalf("seed attested joint-bidder candidate: %v", err)
	}
}

func processJointBiddersPairBatch(
	ctx context.Context,
	queries *internaldb.Queries,
	params internaldb.ProcessJointBiddersPairBatchParams,
) (internaldb.ProcessJointBiddersPairBatchRow, error) {
	var totalUpserted int32
	for range 100000 {
		row, err := queries.ProcessJointBiddersPairBatch(ctx, params)
		totalUpserted += row.UpsertedCount
		if err != nil || row.Completed {
			row.UpsertedCount = totalUpserted
			return row, err
		}
		if row.ProcessedCandidates == 0 {
			return row, fmt.Errorf("pair packet did not make progress: %+v", row)
		}
	}
	return internaldb.ProcessJointBiddersPairBatchRow{}, errors.New("pair batch did not complete")
}

func processJointBiddersTripleBatch(
	ctx context.Context,
	queries *internaldb.Queries,
	params internaldb.ProcessJointBiddersTripleBatchParams,
) (internaldb.ProcessJointBiddersTripleBatchRow, error) {
	var totalUpserted int32
	for range 100000 {
		row, err := queries.ProcessJointBiddersTripleBatch(ctx, params)
		totalUpserted += row.UpsertedCount
		if err != nil || row.Completed {
			row.UpsertedCount = totalUpserted
			return row, err
		}
		if row.ProcessedCandidates == 0 {
			return row, errors.New("triple packet did not make progress")
		}
	}
	return internaldb.ProcessJointBiddersTripleBatchRow{}, errors.New("triple batch did not complete")
}

func prepareJointBiddersSnapshot(
	ctx context.Context,
	queries *internaldb.Queries,
	runID int64,
) (internaldb.PrepareJointBiddersMembershipSnapshotRow, error) {
	for range 1000 {
		snapshot, err := queries.PrepareJointBiddersMembershipSnapshot(ctx, runID)
		if err != nil || snapshot.Ready {
			return snapshot, err
		}
	}
	return internaldb.PrepareJointBiddersMembershipSnapshotRow{}, errors.New("snapshot did not complete")
}

func newMigrationIntegrationProvider(t *testing.T, database *sql.DB) *goose.Provider {
	t.Helper()
	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		database,
		os.DirFS("../../../migrations"),
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		t.Fatalf("create Goose v3.27 migration provider: %v", err)
	}
	return provider
}

func resetMigrationIntegrationDatabase(
	t *testing.T,
	ctx context.Context,
	database *sql.DB,
) {
	t.Helper()
	if _, err := database.ExecContext(
		ctx,
		"DROP SCHEMA public CASCADE; DROP SCHEMA IF EXISTS partnerships CASCADE; DROP SCHEMA IF EXISTS indicators CASCADE; CREATE SCHEMA public;",
	); err != nil {
		t.Fatalf("reset ephemeral PostgreSQL: %v", err)
	}
}

func isJointBiddersRecalculationBuilding(t *testing.T, ctx context.Context, database *sql.DB) bool {
	t.Helper()
	var building bool
	if err := database.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM partnerships.joint_bidders_recalculation_runs
			WHERE status = 'building'
		)
	`).Scan(&building); err != nil {
		t.Fatalf("inspect building joint-bidder run: %v", err)
	}
	return building
}

func assertFrequentCobiddersThreshold(
	t *testing.T,
	ctx context.Context,
	database *sql.DB,
	wantValue string,
) {
	t.Helper()
	var value string
	var valueType string
	if err := database.QueryRowContext(
		ctx,
		`SELECT value, value_type
		 FROM public.service_config
		 WHERE key = 'frequent_cobidders_threshold'`,
	).Scan(&value, &valueType); err != nil {
		t.Fatalf("read frequent co-bidders threshold: %v", err)
	}
	if value != wantValue || valueType != "float" {
		t.Fatalf(
			"frequent co-bidders threshold = (%q, %q), want (%q, %q)",
			value,
			valueType,
			wantValue,
			"float",
		)
	}
}

func assertMigrationVersion(
	t *testing.T,
	ctx context.Context,
	provider *goose.Provider,
	want int64,
) {
	t.Helper()
	got, err := provider.GetDBVersion(ctx)
	if err != nil {
		t.Fatalf("read migration version: %v", err)
	}
	if got != want {
		t.Fatalf("migration version = %d, want %d", got, want)
	}
}

func interruptConcurrentIndexDrop(
	t *testing.T,
	ctx context.Context,
	provider *goose.Provider,
	database *sql.DB,
) {
	t.Helper()

	blocker, err := database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		t.Fatalf("begin index-drop blocker: %v", err)
	}
	defer func() {
		_ = blocker.Rollback()
	}()
	if _, err = blocker.ExecContext(ctx, "SET LOCAL enable_seqscan = off"); err != nil {
		t.Fatalf("force redundant index candidate: %v", err)
	}
	if _, err = blocker.ExecContext(ctx, `
		SELECT trd_buy_id, supplier_bin
		FROM public.tender_participants
		WHERE trd_buy_id IS NOT NULL
		  AND supplier_bin IS NOT NULL
		LIMIT 1
	`); err != nil {
		t.Fatalf("hold snapshot that can reference redundant index: %v", err)
	}

	dropCtx, cancelDrop := context.WithCancel(ctx)
	dropResult := make(chan error, 1)
	go func() {
		_, upErr := provider.UpTo(dropCtx, storageTuningIndexDropVersion)
		dropResult <- upErr
	}()

	deadline := time.NewTimer(30 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(interruptedDropIndexPollInterval)
	defer ticker.Stop()

	invalidObserved := false
	for !invalidObserved {
		select {
		case upErr := <-dropResult:
			cancelDrop()
			t.Fatalf("concurrent index drop completed before fault injection: %v", upErr)
		case <-deadline.C:
			cancelDrop()
			t.Fatal("timed out waiting for concurrent index drop to become interruptible")
		case <-ticker.C:
			if err = database.QueryRowContext(ctx, `
				SELECT NOT index_catalog.indisvalid
				FROM pg_catalog.pg_index index_catalog
				WHERE index_catalog.indexrelid =
					'public.idx_tender_participants_trd_supplier'::regclass
			`).Scan(&invalidObserved); err != nil {
				cancelDrop()
				t.Fatalf("inspect concurrent index drop state: %v", err)
			}
		}
	}

	cancelDrop()
	cancellationDeadline := time.NewTimer(10 * time.Second)
	defer cancellationDeadline.Stop()
	select {
	case upErr := <-dropResult:
		if upErr == nil {
			t.Fatal("fault-injected concurrent index drop unexpectedly succeeded")
		}
	case <-cancellationDeadline.C:
		t.Fatal("timed out waiting for concurrent index drop to observe cancellation")
	}

	assertMigrationVersion(t, ctx, provider, storageTuningPredecessorVersion)
	assertInterruptedDropTarget(t, ctx, database)
	if err = blocker.Rollback(); err != nil {
		t.Fatalf("release index-drop blocker: %v", err)
	}
}

func assertInterruptedDropTarget(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()

	var exactInterruptedTarget bool
	if err := database.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM pg_catalog.pg_class index_class
			INNER JOIN pg_catalog.pg_namespace index_namespace
			  ON index_namespace.oid = index_class.relnamespace
			INNER JOIN pg_catalog.pg_index index_catalog
			  ON index_catalog.indexrelid = index_class.oid
			WHERE index_namespace.nspname = 'public'
			  AND index_class.relname = 'idx_tender_participants_trd_supplier'
			  AND index_class.relkind = 'i'
			  AND index_catalog.indrelid = 'public.tender_participants'::regclass
			  AND NOT index_catalog.indisvalid
			  AND index_catalog.indisready
			  AND index_catalog.indislive
			  AND NOT EXISTS (
				SELECT 1
				FROM pg_catalog.pg_constraint constraint_catalog
				WHERE constraint_catalog.conindid = index_class.oid
			  )
			  AND ARRAY(
				SELECT attribute_catalog.attname
				FROM unnest(index_catalog.indkey) WITH ORDINALITY AS key_attribute(attnum, position)
				INNER JOIN pg_catalog.pg_attribute attribute_catalog
				  ON attribute_catalog.attrelid = index_catalog.indrelid
				 AND attribute_catalog.attnum = key_attribute.attnum
				ORDER BY key_attribute.position
			  ) = ARRAY['trd_buy_id', 'supplier_bin']::name[]
		)
	`).Scan(&exactInterruptedTarget); err != nil {
		t.Fatalf("inspect interrupted redundant index identity: %v", err)
	}
	if !exactInterruptedTarget {
		t.Fatal("fault injection did not preserve the intended invalid redundant index state")
	}
}

func assertStorageTuningState(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()

	var redundantIndexCount int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM pg_catalog.pg_class index_class
		INNER JOIN pg_catalog.pg_namespace index_namespace
		  ON index_namespace.oid = index_class.relnamespace
		WHERE index_namespace.nspname = 'public'
		  AND index_class.relname IN (
			'idx_tender_participants_trd_supplier',
			'idx_contract_payments_contract_id_pay_date',
			'idx_acts_contract_id_type_act',
			'idx_ref_enstru_registry_code',
			'idx_enstru_price_data_lookup'
		  )
	`).Scan(&redundantIndexCount); err != nil {
		t.Fatalf("inspect redundant indexes: %v", err)
	}
	if redundantIndexCount != 0 {
		t.Fatalf("redundant index count = %d, want 0", redundantIndexCount)
	}

	var tunedTableCount int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM (VALUES
			('partnerships.partnership_intensity_years'::regclass, '0.005'::text, '0.005'::text),
			('indicators.anomalous_prices'::regclass, '0.01'::text, '0.005'::text),
			('partnerships.joint_bidders_2_years'::regclass, '0.01'::text, '0.005'::text),
			('partnerships.joint_bidders_3_years'::regclass, '0.01'::text, '0.005'::text),
			('public.company'::regclass, '0.01'::text, '0.005'::text),
			('public.contract_plans'::regclass, '0.02'::text, '0.01'::text),
			('public.contracts'::regclass, '0.02'::text, '0.01'::text),
			('public.tender_participant_sync_queue'::regclass, '0.01'::text, '0.005'::text),
			('public.analytics_company_indicator_counts'::regclass, '0.01'::text, '0.01'::text),
			('public.analytics_company_indicator_yearly_counts'::regclass, '0.01'::text, '0.01'::text)
		) AS expected(table_oid, vacuum_scale_factor, analyze_scale_factor)
		INNER JOIN pg_catalog.pg_class table_catalog
		  ON table_catalog.oid = expected.table_oid
		WHERE table_catalog.reloptions @> ARRAY[
			'autovacuum_vacuum_scale_factor=' || expected.vacuum_scale_factor,
			'autovacuum_analyze_scale_factor=' || expected.analyze_scale_factor
		]
	`).Scan(&tunedTableCount); err != nil {
		t.Fatalf("inspect tuned table options: %v", err)
	}
	if tunedTableCount != 10 {
		t.Fatalf("tuned table count = %d, want 10", tunedTableCount)
	}
}

func assertTenderClaimIndexFootprint(
	t *testing.T,
	ctx context.Context,
	database *sql.DB,
	wantComposite bool,
	wantBranchIndexes int,
) {
	t.Helper()
	var compositeExists bool
	if err := database.QueryRowContext(ctx, `
		SELECT to_regclass('public.idx_tender_participant_sync_queue_claim') IS NOT NULL`,
	).Scan(&compositeExists); err != nil {
		t.Fatalf("read composite tender claim index footprint: %v", err)
	}
	var branchIndexCount int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*) FILTER (WHERE index_name IS NOT NULL)
		FROM (VALUES
			(to_regclass('public.idx_tender_participant_sync_pending_claim')),
			(to_regclass('public.idx_tender_participant_sync_error_claim')),
			(to_regclass('public.idx_tender_participant_sync_running_claim'))
		) indexes(index_name)`).Scan(&branchIndexCount); err != nil {
		t.Fatalf("read branch tender claim index footprint: %v", err)
	}
	if compositeExists != wantComposite || branchIndexCount != wantBranchIndexes {
		t.Fatalf(
			"tender claim indexes composite/branches = %t/%d, want %t/%d",
			compositeExists,
			branchIndexCount,
			wantComposite,
			wantBranchIndexes,
		)
	}
}

func assertQueryStatisticsAccess(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()

	var viewsUsable bool
	if err := database.QueryRowContext(
		ctx,
		`SELECT
			(SELECT count(*) >= 0 FROM public.pg_stat_statements)
			AND (SELECT count(*) >= 0 FROM public.pg_stat_statements_info)`,
	).Scan(&viewsUsable); err != nil {
		t.Fatalf("query pg_stat_statements views: %v", err)
	}
	if !viewsUsable {
		t.Fatal("pg_stat_statements views are not usable")
	}

	var observerIsRestricted, observerCanReadSafe, observerCanReadRaw, rawReaderCanReadRaw bool
	if err := database.QueryRowContext(
		ctx,
		`SELECT
			NOT rolcanlogin
			AND NOT rolsuper
			AND NOT rolcreatedb
			AND NOT rolcreaterole
			AND NOT rolreplication
			AND NOT rolbypassrls,
			has_table_privilege('adalqarau_pg_observer', 'public.adalqarau_pg_stat_statements', 'SELECT'),
			has_table_privilege('adalqarau_pg_observer', 'public.pg_stat_statements', 'SELECT'),
			has_table_privilege('pg_read_all_stats', 'public.pg_stat_statements', 'SELECT')
		FROM pg_catalog.pg_roles
		WHERE rolname = 'adalqarau_pg_observer'`,
	).Scan(
		&observerIsRestricted,
		&observerCanReadSafe,
		&observerCanReadRaw,
		&rawReaderCanReadRaw,
	); err != nil {
		t.Fatalf("query pg_stat_statements access model: %v", err)
	}
	if !observerIsRestricted || !observerCanReadSafe || observerCanReadRaw || !rawReaderCanReadRaw {
		t.Fatalf(
			"unexpected observer access: restricted=%t safe=%t raw=%t raw_reader=%t",
			observerIsRestricted,
			observerCanReadSafe,
			observerCanReadRaw,
			rawReaderCanReadRaw,
		)
	}
}

func TestStorageTuningForwardRepairsInterruptedIndexDropOnEphemeralPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_MIGRATION_INTEGRATION_DSN is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open ephemeral PostgreSQL: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if pingErr := database.PingContext(ctx); pingErr != nil {
		t.Fatalf("ping ephemeral PostgreSQL: %v", pingErr)
	}
	resetMigrationIntegrationDatabase(t, ctx, database)
	provider := newMigrationIntegrationProvider(t, database)
	if _, err = provider.UpTo(ctx, storageTuningPredecessorVersion); err != nil {
		t.Fatalf("apply migration chain before storage tuning: %v", err)
	}
	interruptConcurrentIndexDrop(t, ctx, provider, database)
	results, err := provider.UpTo(ctx, storageTuningLatestVersion)
	if err != nil {
		t.Fatalf("forward-repair interrupted concurrent index drop: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("forward repair applied %d migrations, want 2", len(results))
	}
	assertMigrationVersion(t, ctx, provider, storageTuningLatestVersion)
	assertStorageTuningState(t, ctx, database)
}
