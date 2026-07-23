package db

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readSchemaFile(t *testing.T, path string) string {
	t.Helper()

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read schema file %s: %v", path, err)
	}

	return string(b)
}

func TestSyncPipelineQueriesKeepBoundedClaimsAndLeaseFencing(t *testing.T) {
	t.Parallel()

	query := readSchemaFile(t, filepath.Join("..", "..", "queries", "syncpipeline.sql"))
	for _, required := range []string{
		"WITH pending_candidates AS NOT MATERIALIZED",
		"error_candidates AS NOT MATERIALIZED",
		"running_candidates AS NOT MATERIALIZED",
		"candidates AS NOT MATERIALIZED",
		"LIMIT sqlc.arg('limit')",
		"FOR UPDATE OF q SKIP LOCKED",
		"WHERE q.status = 'pending'\n        OR (q.status = 'error' AND (q.leased_until IS NULL OR q.leased_until < NOW()))\n        OR (q.status = 'running' AND q.leased_until < NOW())",
		"UNION ALL",
		"ORDER BY trd_buy_id",
		"WITH missing_years AS MATERIALIZED",
		"WHERE NOT EXISTS (",
		"FROM archival_contract_sync_tasks existing",
		"FROM missing_years",
		"AND status = sqlc.arg('running_status')",
		"AND lease_owner = sqlc.arg('lease_owner')",
	} {
		if !strings.Contains(query, required) {
			t.Fatalf("sync pipeline query is missing safety contract %q", required)
		}
	}
	if strings.Contains(query, "candidate_limit") {
		t.Fatal("fixed candidate oversampling must not cap progress behind locked queue rows")
	}
	if strings.Count(query, "AND leased_until >= NOW()") != 9 {
		t.Fatal("every owner-fenced checkpoint, complete, release, and fail mutation must require an unexpired lease")
	}
	if strings.Contains(query, "DELETE FROM tender_participant_sync_queue") {
		t.Fatal("completed tender queue rows must remain the permanent dedupe authority")
	}
	if strings.Index(query, "WITH missing_years AS MATERIALIZED") > strings.Index(query, "SELECT MAX(id)") {
		t.Fatal("archival task years must be filtered before contract MAX(id) is evaluated")
	}
}

func TestTenderParticipantClaimIndexMigrationIsConcurrentAndExact(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..",
		"..",
		"migrations",
		"20260722140000_tender_participant_claim_indexes.sql",
	)
	migration := readSchemaFile(t, path)
	for _, required := range []string{
		"-- +goose NO TRANSACTION",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participant_sync_pending_claim",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participant_sync_error_claim",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participant_sync_running_claim",
		"INCLUDE (leased_until)",
		"WHERE status = 'pending'",
		"WHERE status = 'error'",
		"WHERE status = 'running'",
		"NOT index_catalog.indisvalid OR NOT index_catalog.indisready",
		"index_catalog.indisvalid",
		"index_catalog.indisready",
		"index_catalog.indnkeyatts = 1",
		"index_catalog.indnatts = 2",
		"pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = 'trd_buy_id'",
		"pg_get_indexdef(index_catalog.indexrelid, 2, FALSE) = 'leased_until'",
		"pg_get_expr(index_catalog.indpred, index_catalog.indrelid)",
		"RAISE EXCEPTION",
	} {
		if !strings.Contains(migration, required) {
			t.Fatalf("tender claim index migration is missing exact guard %q", required)
		}
	}
	for _, indexName := range []string{
		"idx_tender_participant_sync_pending_claim_retry",
		"idx_tender_participant_sync_error_claim_retry",
		"idx_tender_participant_sync_running_claim_retry",
	} {
		if strings.Count(migration, "DROP INDEX CONCURRENTLY IF EXISTS public."+indexName) != 2 {
			t.Fatalf("retry artifact %s must be dropped before and after invalid-index cleanup", indexName)
		}
	}
}

func TestTenderParticipantCompositeClaimIndexRetirementIsConcurrentAndReversible(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..",
		"..",
		"migrations",
		"20260722141000_retire_tender_participant_composite_claim_index.sql",
	)
	migration := readSchemaFile(t, path)
	for _, required := range []string{
		"-- +goose NO TRANSACTION",
		"DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_queue_claim",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participant_sync_queue_claim",
		"ON public.tender_participant_sync_queue (status, leased_until, trd_buy_id)",
		"WHERE status IN ('pending', 'error', 'running')",
	} {
		if !strings.Contains(migration, required) {
			t.Fatalf("composite claim index retirement is missing %q", required)
		}
	}
}

func TestAllIndicatorsExportQueriesAreScopedAndKeysetBounded(t *testing.T) {
	t.Parallel()

	queries := readSchemaFile(t, filepath.Join("..", "..", "queries", "contract.sql"))
	for _, test := range []struct {
		name      string
		queryName string
		required  []string
		forbidden []string
	}{
		{
			name:      "contracts",
			queryName: "ListContractsExportBatch",
			required: []string{
				"c.id > sqlc.arg('after_id')",
				"c.region_id = ANY(sqlc.narg('region_ids'))",
				"c.fin_year = sqlc.narg('year')",
				"ORDER BY c.id ASC",
				"LIMIT sqlc.arg('limit_count')",
			},
		},
		{
			name:      "payments",
			queryName: "ListContractPaymentsExportBatch",
			required: []string{
				"INNER JOIN contracts c ON c.id = p.contract_id",
				"WHERE (p.contract_id, p.pay_date) > (",
				"sqlc.arg('after_pay_date')::text::timestamptz",
				"c.region_id = ANY(sqlc.narg('region_ids'))",
				"c.fin_year = sqlc.narg('year')",
				"ORDER BY p.contract_id ASC, p.pay_date ASC",
				"LIMIT sqlc.arg('limit_count')",
			},
			forbidden: []string{"contract_ids", " IN ("},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			start := strings.Index(queries, "-- name: "+test.queryName+" :many")
			if start < 0 {
				t.Fatalf("query %s not found", test.queryName)
			}
			query := queries[start:]
			if end := strings.Index(query[1:], "-- name:"); end >= 0 {
				query = query[:end+1]
			}
			for _, required := range test.required {
				if !strings.Contains(query, required) {
					t.Errorf("query %s is missing %q", test.queryName, required)
				}
			}
			for _, forbidden := range test.forbidden {
				if strings.Contains(query, forbidden) {
					t.Errorf("query %s contains forbidden %q", test.queryName, forbidden)
				}
			}
		})
	}

	for _, test := range []struct {
		file, queryName, alias string
	}{
		{"contract_sum_increase.sql", "ListContractDiffsExportBatch", "cd"},
		{"partnership_intensity.sql", "ListPartnershipIntensitiesExportBatch", "csp"},
		{"accelerated_payments.sql", "ListProblematicContractsExportBatch", "pc"},
		{"super_dumping.sql", "ListDumpingContractsExportBatch", "dc"},
		{"minimal_dumping.sql", "ListMinimalDumpingContractsExportBatch", "mdc"},
	} {
		t.Run(test.queryName, func(t *testing.T) {
			contents := readSchemaFile(t, filepath.Join("..", "..", "queries", test.file))
			start := strings.Index(contents, "-- name: "+test.queryName+" :many")
			require.GreaterOrEqual(t, start, 0)
			query := contents[start:]
			if end := strings.Index(query[1:], "-- name:"); end >= 0 {
				query = query[:end+1]
			}
			assert.Contains(t, query, test.alias+".id > sqlc.arg('after_id')")
			assert.Contains(t, query, "ORDER BY "+test.alias+".id ASC")
			assert.Contains(t, query, "LIMIT sqlc.arg('limit_count')")
			assert.NotContains(t, query, "OFFSET")
		})
	}

	for _, test := range []struct{ file, queryName string }{
		{"joint_bidders.sql", "ListJointBiddersPairsExportBatch"},
		{"joint_bidders.sql", "ListJointBiddersTriplesExportBatch"},
		{"anomalous_prices.sql", "ListAnomalousPricesExportBatch"},
		{"contract_fragmentation.sql", "ListContractFragmentationsExportBatch"},
		{"suspicious_contracts.sql", "ListSuspiciousContractsExportBatch"},
	} {
		t.Run(test.queryName, func(t *testing.T) {
			contents := readSchemaFile(t, filepath.Join("..", "..", "queries", test.file))
			start := strings.Index(contents, "-- name: "+test.queryName+" :many")
			require.GreaterOrEqual(t, start, 0)
			query := contents[start:]
			if end := strings.Index(query[1:], "-- name:"); end >= 0 {
				query = query[:end+1]
			}
			assert.Contains(t, query, "sqlc.arg('after_id')")
			assert.Contains(t, query, "LIMIT sqlc.arg('limit_count')")
			assert.NotContains(t, query, "OFFSET")
		})
	}
}

func TestLatencyMigrationsRetainStrictCatalogAndRolloutGuards(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..")
	tests := []struct {
		name     string
		path     string
		required []string
	}{
		{
			name: "recalculation generation",
			path: filepath.Join(root, "migrations", "20260716130500_suspicious_recalculation_generation.sql"),
			required: []string{
				"requested_generation BIGINT NOT NULL",
				"processed_generation BIGINT NOT NULL",
				"i.indisprimary",
				"i.indisvalid",
				"i.indisready",
				"processed_generation <= requested_generation",
			},
		},
		{
			name: "company risk materialized views",
			path: filepath.Join(root, "migrations", "20260716131000_populate_company_risk_views.sql"),
			required: []string{
				"c.relkind = 'm'",
				"c.relispopulated",
				"i.indisunique",
				"i.indisvalid",
				"i.indisready",
				"i.indpred IS NULL",
				"index_namespace.nspname = 'public'",
				"index_class.relkind = 'i'",
				"access_method.amname = 'btree'",
				"i.indexprs IS NULL",
				"i.indnkeyatts = CARDINALITY(view_record.key_names)",
				"i.indnatts = CARDINALITY(view_record.key_names)",
				"key_attribute.attnum = i.indkey[key_position.position - 1]",
				"key_attribute.attname IS DISTINCT FROM view_record.key_names[key_position.position]",
				"REFRESH MATERIALIZED VIEW public.%I",
				"RAISE EXCEPTION",
			},
		},
		{
			name: "indicator weight seed",
			path: filepath.Join(root, "migrations", "20260716130400_seed_suspicious_indicator_weights.sql"),
			required: []string{
				"indicator_weights has incompatible catalog definitions",
				"ON CONFLICT (indicator_id) DO NOTHING",
				"weights.updated_at IS NULL",
			},
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			migration := readSchemaFile(t, test.path)
			for _, required := range test.required {
				if !strings.Contains(migration, required) {
					t.Fatalf("%s is missing rollout guard %q", test.path, required)
				}
			}
		})
	}
}

func TestYearScopeRegionMigrationAcceptsOnlyTheExactExistingConstraint(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..",
		"..",
		"migrations",
		"20260630160000_year_scope_indicators_by_region.sql",
	)
	migration := readSchemaFile(t, path)
	for _, required := range []string{
		"-- +goose StatementBegin",
		"c.contype = 'u'",
		"c.convalidated",
		"NOT c.condeferrable",
		"NOT c.condeferred",
		"c.conkey = ARRAY[",
		"a.attname = 'region_id'",
		"a.attname = 'indicator'",
		"a.attname = 'fin_year'",
		"ADD CONSTRAINT analytics_indicators_by_region_region_id_indicator_fin_year_key",
		"UNIQUE (region_id, indicator, fin_year)",
		"RAISE EXCEPTION '% has an incompatible definition'",
		"-- +goose StatementEnd",
	} {
		if !strings.Contains(migration, required) {
			t.Fatalf("year-scope region migration is missing retry guard %q", required)
		}
	}
}

func TestUnloadPublicationCleanupMigrationPersistsReconciliationState(t *testing.T) {
	t.Parallel()

	migration := readSchemaFile(t, filepath.Join(
		"..", "..", "migrations", "20260723120000_unload_publication_cleanup.sql",
	))
	for _, required := range []string{
		"publication_bucket TEXT",
		"publication_key TEXT",
		"publication_token TEXT",
		"publication_worker_id TEXT",
		"publication_lease_token TEXT",
		"publication_created_at TIMESTAMPTZ",
		"publication_cleanup_lease_token TEXT",
		"publication_cleanup_retry_not_before TIMESTAMPTZ",
		"unload_requests_publication_state_chk",
		"VALIDATE CONSTRAINT unload_requests_publication_state_chk",
		"idx_unload_requests_publication_cleanup",
		"WHERE publication_key IS NOT NULL",
	} {
		if !strings.Contains(migration, required) {
			t.Fatalf("publication cleanup migration is missing %q", required)
		}
	}
}

func TestUnloadPublicationQueriesFenceRetriesAndReconcileByCommittedState(t *testing.T) {
	t.Parallel()

	queries := readSchemaFile(t, filepath.Join("..", "..", "queries", "unload_excel.sql"))
	for _, required := range []string{
		"AND ur0.publication_key IS NULL",
		"AND ur.publication_key IS NULL",
		"-- name: RecordUnloadPublicationObject :one",
		"-- name: ClaimNextUnloadPublicationCleanup :one",
		"ur0.status = sqlc.arg('status_completed')",
		"ur0.locked_by = ur0.publication_worker_id",
		"ur0.lease_token = ur0.publication_lease_token",
		"publication_cleanup_lease_expires_at <= NOW()",
	} {
		if !strings.Contains(queries, required) {
			t.Fatalf("unload publication queries are missing %q", required)
		}
	}
}

func TestUnloadCreationNotificationMigrationsSeparateDDLAndBackfill(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..", "migrations")
	ddl := readSchemaFile(
		t,
		filepath.Join(root, "20260716130000_unload_creation_notification.sql"),
	)
	backfill := readSchemaFile(
		t,
		filepath.Join(root, "20260716130001_backfill_unload_creation_notifications.sql"),
	)

	for _, required := range []string{
		"ALTER TABLE public.unload_requests",
		"ADD COLUMN IF NOT EXISTS created_notification_sent_at TIMESTAMPTZ DEFAULT NOW()",
		"created_notification_sent_at SET DEFAULT NOW()",
		"marker_default IS NULL",
		"LOWER(REGEXP_REPLACE(marker_default, '[[:space:]]+', '', 'g')) NOT IN",
		"'now()'",
		"'current_timestamp'",
		"created_notification_attempts must default to 0",
		"created_notification_lease_expires_at",
		"created_notification_retry_not_before",
	} {
		if !strings.Contains(ddl, required) {
			t.Fatalf("notification DDL migration is missing %q", required)
		}
	}
	if strings.Contains(ddl, "UPDATE public.unload_requests") {
		t.Fatal("notification DDL migration must commit before the table backfill")
	}
	if strings.Contains(backfill, "ALTER TABLE") {
		t.Fatal("notification backfill migration must not acquire the DDL lock")
	}
	for _, required := range []string{
		"UPDATE public.unload_requests",
		"WHERE created_notification_sent_at IS NULL",
		"historical unload creation-notification backfill is incomplete",
		"Historical rows must never become notification-eligible during rollback",
	} {
		if !strings.Contains(backfill, required) {
			t.Fatalf("notification backfill migration is missing %q", required)
		}
	}
}

func TestCompanyRiskReadinessQueryRequiresExactPublicBtreeIndexes(t *testing.T) {
	t.Parallel()

	query := readSchemaFile(t, filepath.Join("..", "..", "queries", "company_indicators.sql"))
	for _, required := range []string{
		"idx_namespace.nspname = sqlc.arg('schema_name')",
		"idx.relkind = 'i'",
		"access_method.amname = 'btree'",
		"i.indisunique",
		"i.indisvalid",
		"i.indisready",
		"i.indpred IS NULL",
		"i.indexprs IS NULL",
		"WHEN 'mv_company_risk' THEN 1",
		"WHEN 'mv_company_risk_trend' THEN 2",
		"i.indnatts = i.indnkeyatts",
		"key_attribute.attnum = i.indkey[expected_key.position::integer - 1]",
		"key_attribute.attname IS DISTINCT FROM expected_key.column_name",
		"ARRAY['company_bin']::text[]",
		"ARRAY['company_bin', 'period']::text[]",
	} {
		if !strings.Contains(query, required) {
			t.Fatalf("company risk readiness query is missing exact index guard %q", required)
		}
	}
}

func TestUnloadCreationNotificationIndexMigrationIsRetrySafeAndExact(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..",
		"..",
		"migrations",
		"20260716130002_unload_creation_notification_index.sql",
	)
	migration := readSchemaFile(t, path)
	drop := "DROP INDEX CONCURRENTLY IF EXISTS public.idx_unload_requests_creation_notification_queue"
	create := "CREATE INDEX CONCURRENTLY idx_unload_requests_creation_notification_queue"
	if dropPosition, createPosition := strings.Index(migration, drop), strings.Index(migration, create); dropPosition < 0 || createPosition < 0 || dropPosition > createPosition {
		t.Fatal("notification index migration must concurrently drop a failed artifact before creating")
	}
	if strings.Count(migration, drop) != 2 {
		t.Fatal("notification index migration must concurrently drop in both retry-safe Up and Down")
	}
	for _, required := range []string{
		"-- +goose NO TRANSACTION",
		"ON public.unload_requests (created_at, id)",
		"WHERE created_notification_sent_at IS NULL",
		"index_catalog.indisvalid",
		"index_catalog.indisready",
		"index_catalog.indnkeyatts = 2",
		"index_catalog.indnatts = 2",
		"index_catalog.indexprs IS NULL",
		"index_catalog.indpred IS NOT NULL",
		"pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = 'created_at'",
		"pg_get_indexdef(index_catalog.indexrelid, 2, FALSE) = 'id'",
		"created_notification_sent_atisnull",
		"RAISE EXCEPTION",
	} {
		if !strings.Contains(migration, required) {
			t.Fatalf("notification index migration is missing exact guard %q", required)
		}
	}
}

func TestUnitQuantityComparisonIndexMigrationIsConcurrentAndExact(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..",
		"..",
		"migrations",
		"20260716150000_unit_quantity_comparison_index.sql",
	)
	migration := readSchemaFile(t, path)
	for _, required := range []string{
		"-- +goose NO TRANSACTION",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_plans_unit_quantity_comparison",
		"ON public.contract_plans",
		"ref_enstru_code",
		"ref_units_code",
		"::double precision) DESC",
		"index_catalog.indisvalid",
		"index_catalog.indisready",
		"index_catalog.indnkeyatts = 5",
		"index_catalog.indnatts = 5",
		"index_catalog.indexprs IS NOT NULL",
		"index_catalog.indpred IS NOT NULL",
		"index_catalog.indoption::text = '0 0 3 0 0'",
		"pg_get_indexdef(index_catalog.indexrelid, 3, FALSE) = unit_price_expression",
		"pg_get_expr(index_catalog.indpred, index_catalog.indrelid) = comparison_predicate",
		"NOT index_catalog.indisvalid OR NOT index_catalog.indisready",
		"RENAME TO idx_contract_plans_unit_quantity_comparison_retry",
		"DROP INDEX CONCURRENTLY IF EXISTS public.idx_contract_plans_unit_quantity_comparison_retry",
		"DROP INDEX CONCURRENTLY IF EXISTS public.idx_contract_plans_unit_quantity_comparison",
		"RAISE EXCEPTION",
	} {
		if !strings.Contains(migration, required) {
			t.Fatalf("unit quantity comparison index migration is missing guard %q", required)
		}
	}
	if strings.Contains(migration, "pln_point_year") {
		t.Fatal("unit quantity comparison index must preserve contract-year semantics without relying on plan-point year")
	}
	canonicalDrop := "DROP INDEX CONCURRENTLY IF EXISTS public.idx_contract_plans_unit_quantity_comparison;"
	if strings.Index(migration, canonicalDrop) < strings.Index(migration, "-- +goose Down") {
		t.Fatal("unit quantity comparison migration must not pre-drop a healthy index")
	}
}

func TestCompanySearchOrderingIndexesAreConcurrentAndExact(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..",
		"..",
		"migrations",
		"20260716151000_company_search_ordering_indexes.sql",
	)
	migration := readSchemaFile(t, path)
	for _, required := range []string{
		"-- +goose NO TRANSACTION",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_mv_company_risk_score",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_analytics_company_indicator_without_contract_sum_increase",
		"ON public.mv_company_risk",
		"ON public.analytics_company_indicator_counts",
		"index_catalog.indisvalid",
		"index_catalog.indisready",
		"index_catalog.indnkeyatts = 2",
		"index_catalog.indnatts = 2",
		"index_catalog.indoption::text = '3 0'",
		"NOT index_catalog.indisvalid OR NOT index_catalog.indisready",
		"ALTER INDEX public.%I RENAME TO %I",
		"DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_count_csi_retry",
		"pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = count_expression",
		"pg_get_expr(index_catalog.indpred, index_catalog.indrelid) = count_predicate",
		"DROP INDEX CONCURRENTLY IF EXISTS public.idx_analytics_company_indicator_without_contract_sum_increase",
		"DROP INDEX CONCURRENTLY IF EXISTS public.idx_mv_company_risk_score",
		"RAISE EXCEPTION",
	} {
		if !strings.Contains(migration, required) {
			t.Fatalf("company search ordering index migration is missing guard %q", required)
		}
	}
	canonicalDrop := "DROP INDEX CONCURRENTLY IF EXISTS public.idx_mv_company_risk_score;"
	if strings.Index(migration, canonicalDrop) < strings.Index(migration, "-- +goose Down") {
		t.Fatal("company search ordering migration must not pre-drop healthy indexes")
	}
}

func TestCompanySearchLookupIndexesAreConcurrentAndExact(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..",
		"..",
		"migrations",
		"20260716152000_company_search_lookup_indexes.sql",
	)
	migration := readSchemaFile(t, path)
	for _, required := range []string{
		"-- +goose NO TRANSACTION",
		"CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_bin_pattern",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_name_ru_search",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_name_kk_trgm",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_full_name_kk_trgm",
		"text_pattern_ops",
		"tsvector_ops",
		"gin_trgm_ops",
		"index_catalog.indisvalid",
		"index_catalog.indisready",
		"index_catalog.indnkeyatts = 1",
		"index_catalog.indnatts = 1",
		"NOT index_catalog.indisvalid OR NOT index_catalog.indisready",
		"ALTER INDEX public.%I RENAME TO %I",
		"DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_name_ru_search_retry",
		"pg_trgm must be installed in the public schema",
		"pg_get_indexdef(index_catalog.indexrelid, 1, FALSE) = expected.key_definition",
		"DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_bin_pattern",
		"RAISE EXCEPTION",
	} {
		if !strings.Contains(migration, required) {
			t.Fatalf("company search lookup index migration is missing guard %q", required)
		}
	}
	canonicalDrop := "DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_bin_pattern;"
	if strings.Index(migration, canonicalDrop) < strings.Index(migration, "-- +goose Down") {
		t.Fatal("company search lookup migration must not pre-drop healthy indexes")
	}
}

func TestMigrationAndSqlcSchemaIdsAreAutogenerated(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..")

	tests := []struct {
		name string
		path string
		tbl  string
	}{
		{
			name: "anomalous_prices.id in migration",
			path: filepath.Join(root, "migrations", "20260625000000_greenfield_schema.sql"),
			tbl:  "anomalous_prices",
		},
		{
			name: "contract_fragmentation.id in migration",
			path: filepath.Join(root, "migrations", "20260625000000_greenfield_schema.sql"),
			tbl:  "contract_fragmentation",
		},
		{
			name: "anomalous_prices.id in sqlc schema",
			path: filepath.Join(root, "sqlc", "schema.sql"),
			tbl:  "anomalous_prices",
		},
		{
			name: "contract_fragmentation.id in sqlc schema",
			path: filepath.Join(root, "sqlc", "schema.sql"),
			tbl:  "contract_fragmentation",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			schema := readSchemaFile(t, tt.path)
			re := regexp.MustCompile(
				`(?i)CREATE TABLE IF NOT EXISTS indicators\.` + tt.tbl + ` \(\n\s*id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY`,
			)
			if !re.MatchString(schema) {
				t.Fatalf(
					"expected table %s in %s to define id as GENERATED BY DEFAULT AS IDENTITY",
					tt.tbl,
					tt.path,
				)
			}
		})
	}
}

func TestProtectedIndicatorStatusIndexesMatchNationalStatusQuery(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..")
	migration := readSchemaFile(
		t,
		filepath.Join(
			root,
			"migrations",
			"20260715130000_protected_indicator_year_status_indexes.sql",
		),
	)
	for _, table := range []string{
		"seasonal_year_end_spike",
		"duplicate_plan_costs",
		"unit_quantity_anomalies",
	} {
		pattern := `(?is)CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_` + table +
			`_year_status\s+ON indicators\.` + table +
			`\s*\(year, status\)\s+WHERE hidden = false;`
		if !regexp.MustCompile(pattern).MatchString(migration) {
			t.Fatalf("expected matching partial year/status index for %s", table)
		}
	}
}

func TestRedundantIndexMigrationDropsOnlyMeasuredExactDuplicates(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..",
		"..",
		"migrations",
		"20260722130000_drop_exact_redundant_indexes.sql",
	)
	migration := readSchemaFile(t, path)
	wantDrops := map[string]bool{
		"public.idx_tender_participants_trd_supplier":       true,
		"public.idx_contract_payments_contract_id_pay_date": true,
		"public.idx_acts_contract_id_type_act":              true,
		"public.idx_ref_enstru_registry_code":               true,
		"public.idx_enstru_price_data_lookup":               true,
	}
	dropPattern := regexp.MustCompile(`(?m)^DROP INDEX CONCURRENTLY IF EXISTS ([^;]+);$`)
	drops := dropPattern.FindAllStringSubmatch(migration, -1)
	if len(drops) != len(wantDrops) {
		t.Fatalf("redundant-index migration drops %d indexes, want %d", len(drops), len(wantDrops))
	}
	for _, drop := range drops {
		if !wantDrops[drop[1]] {
			t.Errorf("redundant-index migration unexpectedly drops %s", drop[1])
		}
	}

	for _, required := range []string{
		"-- +goose NO TRANSACTION",
		"pg_catalog.pg_constraint",
		"constraint_catalog.conindid = target_index_oid",
		"constraint_catalog.conkey = key_attnums",
		"index_catalog.indisvalid",
		"index_catalog.indisready",
		"index_catalog.indislive",
		"target_catalog.indkey = keeper_catalog.indkey",
		"target_catalog.indcollation = keeper_catalog.indcollation",
		"target_catalog.indclass = keeper_catalog.indclass",
		"target_catalog.indoption = keeper_catalog.indoption",
		"pg_get_indexdef(target_index_oid, key_position, FALSE)",
		"Exact identity is the repair guard",
		"CONTINUE;",
		"forward-repair a partial Up",
	} {
		if !strings.Contains(migration, required) {
			t.Errorf("redundant-index migration is missing safety contract %q", required)
		}
	}
	for _, forbidden := range []string{"VACUUM FULL", "DELETE FROM", "CREATE DATABASE"} {
		if strings.Contains(migration, forbidden) {
			t.Errorf("redundant-index migration contains forbidden operation %q", forbidden)
		}
	}
}

func TestHotTableAutovacuumMigrationTargetsMeasuredTables(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..",
		"..",
		"migrations",
		"20260722131000_tune_hot_table_autovacuum.sql",
	)
	migration := readSchemaFile(t, path)
	want := map[string][2]string{
		"partnerships.partnership_intensity_years":         {"0.005", "0.005"},
		"indicators.anomalous_prices":                      {"0.01", "0.005"},
		"partnerships.joint_bidders_2_years":               {"0.01", "0.005"},
		"partnerships.joint_bidders_3_years":               {"0.01", "0.005"},
		"public.company":                                   {"0.01", "0.005"},
		"public.contract_plans":                            {"0.02", "0.01"},
		"public.contracts":                                 {"0.02", "0.01"},
		"public.tender_participant_sync_queue":             {"0.01", "0.005"},
		"public.analytics_company_indicator_counts":        {"0.01", "0.01"},
		"public.analytics_company_indicator_yearly_counts": {"0.01", "0.01"},
	}
	alterPattern := regexp.MustCompile(`(?m)^ALTER TABLE ([a-z0-9_.]+) SET \(\n    autovacuum_vacuum_scale_factor = ([0-9.]+),\n    autovacuum_analyze_scale_factor = ([0-9.]+)\n\);$`)
	alters := alterPattern.FindAllStringSubmatch(migration, -1)
	if len(alters) != len(want) {
		t.Fatalf("autovacuum migration alters %d tables, want %d", len(alters), len(want))
	}
	for _, alter := range alters {
		settings, ok := want[alter[1]]
		if !ok {
			t.Errorf("autovacuum migration unexpectedly alters %s", alter[1])
			continue
		}
		if alter[2] != settings[0] || alter[3] != settings[1] {
			t.Errorf("%s settings = (%s, %s), want (%s, %s)", alter[1], alter[2], alter[3], settings[0], settings[1])
		}
	}
	for _, required := range []string{
		"table_catalog.reloptions @> ARRAY[",
		"autovacuum_vacuum_scale_factor=",
		"autovacuum_analyze_scale_factor=",
		"remain in place during application rollback",
	} {
		if !strings.Contains(migration, required) {
			t.Errorf("autovacuum migration is missing retry/rollback contract %q", required)
		}
	}
	for _, forbidden := range []string{"VACUUM FULL", "DELETE FROM", "CREATE DATABASE"} {
		if strings.Contains(migration, forbidden) {
			t.Errorf("autovacuum migration contains forbidden operation %q", forbidden)
		}
	}
}

func TestFrequentCobiddersThresholdMigrationIsGuardedAndForwardOnly(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..")
	greenfield := readSchemaFile(
		t,
		filepath.Join(root, "migrations", "20260625000000_greenfield_schema.sql"),
	)
	alignedSeed := "('frequent_cobidders_threshold', '70', 'float'"
	legacySeed := "('frequent_cobidders_threshold', '50', 'float'"
	if !strings.Contains(greenfield, alignedSeed) {
		t.Fatalf("greenfield schema is missing aligned threshold seed %q", alignedSeed)
	}
	if strings.Contains(greenfield, legacySeed) {
		t.Fatalf("greenfield schema retains legacy threshold seed %q", legacySeed)
	}

	migration := readSchemaFile(
		t,
		filepath.Join(root, "migrations", "20260722100000_align_frequent_cobidders_threshold.sql"),
	)
	for _, required := range []string{
		"frequent_cobidders_threshold service config is required",
		"frequent_cobidders_threshold must be numeric",
		"frequent_cobidders_threshold must be 50 during guarded transition or already be 70",
		"INTO STRICT current_value",
		"FOR UPDATE",
		"current_threshold NOT IN (50, 70)",
		"target_threshold NUMERIC NOT NULL CHECK (target_threshold = 70)",
		"joint_bidders_recalculation_batches",
		"joint_bidders_tender_membership_snapshot",
		"joint_bidders_2_shadow",
		"joint_bidders_3_shadow",
		"joint_bidders_recalculation_one_building_idx",
		"joint_bidders_snapshot_supplier_batch_idx",
		"status IN ('building', 'published', 'failed', 'aborted')",
		"snapshot_completed_at TIMESTAMPTZ",
		"retained_until TIMESTAMPTZ",
		"GREATEST(2016, EXTRACT(YEAR FROM CURRENT_DATE)::integer)",
		"joint bidder migration catalog validation failed",
	} {
		if !strings.Contains(migration, required) {
			t.Fatalf("threshold migration is missing guard %q", required)
		}
	}
	if strings.Contains(migration, "SET value = '70'") {
		t.Fatal("transition migration publishes the threshold before shadow calculation")
	}

	versionedMigration := readSchemaFile(
		t,
		filepath.Join(root, "migrations", "20260722230000_version_joint_bidder_publication.sql"),
	)
	for _, required := range []string{
		"active_serving_generation",
		"active_serving_through_year",
		"joint_bidders_2_active",
		"joint_bidders_3_active",
		"abort_joint_bidders_recalculation",
		"publication progress transition is immutable",
		"joint_bidders_snapshot_packets",
		"joint_bidders_pair_packets",
		"input_row_count BIGINT NOT NULL",
		"joint_bidders_triple_packets_pending_validation_idx",
		"joint_bidders_publication_pending_idx",
		"joint_bidders_2_identity",
		"joint_bidders_3_identity",
		"packet_temp_bytes_per_input_row",
	} {
		if !strings.Contains(versionedMigration, required) {
			t.Fatalf("versioned publication migration is missing %q", required)
		}
	}

	correctionMigration := readSchemaFile(t, filepath.Join(root, "migrations", "20260723010000_stabilize_joint_bidder_workflow.sql"))
	for _, required := range []string{
		"joint_bidders_2_workflow",
		"joint_bidders_snapshot_tender_supplier_idx",
		"joint_bidders_pair_aggregates",
		"joint_bidders_triple_batch_progress",
		"joint bidder staging rows cannot relocate",
		"packet_candidate_checksum",
		"joint_bidders_event_arity_backfill_report",
		"joint_bidder_arity",
		"100000*request.packet_wal_bytes_per_output_row",
		"LEAST(request.packet_input_row_limit,50000)*2*request.packet_temp_bytes_per_input_row",
		"COALESCE(request.packet_temp_capacity_bytes,9223372036854775807)",
		"COALESCE(request.packet_wal_capacity_bytes,9223372036854775807)",
	} {
		if !strings.Contains(correctionMigration, required) {
			t.Fatalf("architectural correction migration is missing %q", required)
		}
	}

	queries := readSchemaFile(t, filepath.Join(root, "queries", "joint_bidders.sql"))
	for _, required := range []string{
		"PrepareJointBiddersMembershipSnapshot",
		"PreflightJointBiddersRecalculation",
		"CheckJointBiddersPacketCapacity",
		"RequestJointBiddersRecalculation",
		"ProcessJointBiddersPairBatch",
		"ProcessJointBiddersTripleBatch",
		"ListIncompleteJointBiddersBatches",
		"MarkJointBiddersRecalculationFailed",
		"AbortJointBiddersRecalculation",
		"PublishJointBiddersRecalculation",
		"SELECT DISTINCT",
		"participant.supplier_bin",
		"sqlc.arg('month')::integer target_month",
		"BETWEEN 2016 AND run.through_year",
		"request.requested_generation > request.published_generation",
		"snapshot.trd_buy_id>cursor.last_tender_id",
		"member_count<=200",
		"second_edge.neighbor_bin>first_edge.neighbor_bin",
		"cumulative_fanout<=50000",
		"IS DISTINCT FROM",
		"LIMIT 5001",
		"LIMIT 5000",
		"LIMIT 256",
		"100000::numeric AS packet_output_rows",
		"value.output_row_count<=value.candidate_count*2",
		"joint_bidders_publication_progress",
		"SET value=final_ready.target_threshold::text",
		"status='published'",
		"DELETE FROM indicator_response_cache",
		"INTERVAL '7 days'",
	} {
		if !strings.Contains(queries, required) {
			t.Fatalf("packetized recalculation queries are missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"candidate_keys_unbounded",
		"ProcessJointBiddersPairsByYear",
		"ProcessJointBiddersTriplesForYear",
		"max_participants_per_tender",
		"50::int AS max_participants_per_tender",
		"joint_bidders_triple_accumulator",
		"RecoverJointBiddersRecalculation",
		"IsJointBiddersRecalculationBuilding",
	} {
		if strings.Contains(queries, forbidden) {
			t.Fatalf("packetized recalculation retains forbidden query fragment %q", forbidden)
		}
	}

	for _, readQuery := range []string{"home.sql", "company_indicators.sql", "indicator_metadata.sql", "analytics.sql"} {
		contents := readSchemaFile(t, filepath.Join(root, "queries", readQuery))
		if strings.Contains(contents, "partnerships.joint_bidders_2_years") ||
			strings.Contains(contents, "partnerships.joint_bidders_3_years") {
			t.Fatalf("%s bypasses the atomic active-generation views", readQuery)
		}
	}

	pairStart := strings.Index(queries, "-- name: ProcessJointBiddersPairBatch")
	tripleStart := strings.Index(queries, "-- name: ProcessJointBiddersTripleBatch")
	publishStart := strings.Index(queries, "-- name: PublishJointBiddersRecalculation")
	if pairStart < 0 || tripleStart <= pairStart || publishStart <= tripleStart {
		t.Fatal("could not isolate pair/triple packet query regions")
	}
	if strings.Contains(queries[:publishStart], "partnerships.joint_bidders_2_years") ||
		strings.Contains(queries[:publishStart], "partnerships.joint_bidders_3_years") {
		t.Fatal("joint-bidder public reads bypass the atomic active-generation views")
	}
	validationEnd := strings.Index(queries[publishStart:], "), active_run AS MATERIALIZED")
	if validationEnd < 0 {
		t.Fatal("could not isolate publication metadata validation")
	}
	validationSQL := queries[publishStart : publishStart+validationEnd]
	for _, forbidden := range []string{
		"FROM partnerships.joint_bidders_tender_membership_snapshot",
		"FROM partnerships.joint_bidders_2_shadow",
		"FROM partnerships.joint_bidders_3_shadow",
	} {
		if strings.Contains(validationSQL, forbidden) {
			t.Fatalf("final publication validation performs a full-run row scan: %s", forbidden)
		}
	}

	for name, batchSQL := range map[string]string{
		"pair":   queries[pairStart:tripleStart],
		"triple": queries[tripleStart:publishStart],
	} {
		if strings.Contains(batchSQL, "FROM contracts") || strings.Contains(batchSQL, "JOIN tender_participants") {
			t.Fatalf("%s packet rescans mutable source tables instead of the run snapshot", name)
		}
		if !strings.Contains(batchSQL, "joint_bidders_tender_membership_snapshot") {
			t.Fatalf("%s packet does not read the immutable run snapshot", name)
		}
	}
}

func TestJointBiddersDeploymentFencesOlderBinariesBeforeMigration(t *testing.T) {
	t.Parallel()

	workflow := readSchemaFile(
		t,
		filepath.Join("..", "..", "..", "..", ".github", "workflows", "backend-docker.yml"),
	)
	runbook := readSchemaFile(t, filepath.Join("..", "..", "README.md"))
	backendConfig := readSchemaFile(t, filepath.Join("..", "..", "config", "config.yaml"))
	fence := readSchemaFile(
		t,
		filepath.Join("..", "..", "..", "..", ".github", "scripts", "assert-no-backend-writers.sh"),
	)
	arityPreflight := readSchemaFile(
		t,
		filepath.Join("..", "..", "..", "..", ".github", "scripts", "joint-bidder-arity-preflight.sql"),
	)
	arityCheck := readSchemaFile(
		t,
		filepath.Join("..", "..", "..", "..", ".github", "scripts", "check-joint-bidder-arity-preflight.sh"),
	)
	postgresPreflight := readSchemaFile(
		t,
		filepath.Join("..", "..", "..", "..", ".github", "scripts", "postgres-migration-preflight.sh"),
	)
	forwardRecovery := readSchemaFile(
		t,
		filepath.Join("..", "..", "..", "..", ".github", "scripts", "forward-recover-backend.sh"),
	)
	deploymentFence := workflow + "\n" + fence + "\n" + arityPreflight + "\n" + arityCheck + "\n" + postgresPreflight + "\n" + forwardRecovery
	stop := strings.Index(workflow, "stop -t 180 adalqarau")
	writersDrained := strings.Index(workflow, "old-writer-sessions-terminated")
	preflight := strings.Index(workflow, `< "$ARITY_PREFLIGHT_SQL" > "$ARITY_PREFLIGHT_OUTPUT"`)
	preflightCheck := strings.Index(workflow, `"$ARITY_PREFLIGHT_CHECK" "$ARITY_PREFLIGHT_OUTPUT"`)
	preflightPassedMarker := strings.Index(workflow, `touch "$BACKUP_DIR/joint-bidder-arity-preflight-passed"`)
	postgresPreflightRun := strings.Index(workflow, `/.github/scripts/postgres-migration-preflight.sh"`)
	postgresPreflightPassedMarker := strings.Index(workflow, `touch "$BACKUP_DIR/postgres-migration-preflight-passed"`)
	preMigrationFence := strings.Index(workflow, `"$WRITER_FENCE" "$PREVIOUS_IMAGE_ID" "immediately before migrator"`)
	migrationMarker := strings.Index(workflow, `touch "$BACKUP_DIR/migration-started"`)
	migration := strings.Index(workflow, "--profile migrations run --rm --no-deps migrator")
	if stop < 0 || writersDrained <= stop || preflight <= writersDrained || preflightCheck <= preflight ||
		preflightPassedMarker <= preflightCheck || postgresPreflightRun <= preflightPassedMarker ||
		postgresPreflightPassedMarker <= postgresPreflightRun || preMigrationFence <= postgresPreflightPassedMarker ||
		migrationMarker <= preMigrationFence || migration <= migrationMarker {
		t.Fatal("backend deploy must drain writers, execute both preflights, fence again, set the migration marker, then migrate")
	}
	recovery := strings.Index(workflow, "- name: Recover previous deployment after failure or cancellation")
	rollbackMarkerCheck := strings.Index(workflow, `if [ -f "$BACKUP_DIR/migration-started" ]; then`)
	forwardOnlyOutcome := strings.Index(workflow, `ROLLBACK_RESULT="forward-recovery-required-old-image-fenced"`)
	preMigrationOutcome := strings.Index(workflow, `ROLLBACK_RESULT="pre-migration-failure-previous-workload-restored"`)
	if recovery < 0 || rollbackMarkerCheck <= recovery || forwardOnlyOutcome <= rollbackMarkerCheck || preMigrationOutcome <= forwardOnlyOutcome {
		t.Fatal("backend recovery must check the migration marker before choosing candidate-or-newer recovery or pre-migration workload restoration")
	}
	for _, required := range []string{
		"to_regclass('partnerships.joint_bidders_2_years')",
		"to_regclass('partnerships.joint_bidders_3_years')",
		"to_regclass('partnerships.joint_bidders_2_identity')",
		"to_regclass('partnerships.joint_bidders_3_identity')",
		"\\gexec",
	} {
		if !strings.Contains(arityPreflight, required) {
			t.Fatalf("joint-bidder preflight is missing dynamic schema selection %q", required)
		}
	}
	for _, forbidden := range []string{
		"FROM partnerships.joint_bidders_2_identity",
		"FROM partnerships.joint_bidders_3_identity",
	} {
		if strings.Contains(arityPreflight, forbidden) {
			t.Fatalf("joint-bidder preflight statically references an absent identity table: %q", forbidden)
		}
	}
	for _, required := range []string{
		"previous-image-id",
		"all-backend-images-fenced",
		"com.docker.compose.service",
		"(adalqarau-)?(runtime|api|cron-scheduler|cron-runner|sync-worker|telegram-bot|e2e-principal)",
		"Could not inspect container",
		"regardless of image tag, digest, alias, image ID, registry, entrypoint wrapper, or restart policy",
		"rm -f adalqarau",
		"MAINTENANCE_LOCK: /run/lock/adalqarau-docker-maintenance.lock",
		"flock -w 1800 9",
		"Split runtime/migrator roles require an audited temporary privilege revocation",
		"old-writer-sessions-terminated",
		"pg_terminate_backend",
		"BEGIN TRANSACTION READ ONLY",
		"pair_only",
		"triple_only",
		"ambiguous",
		"missing",
		"active_journals",
		"joint-bidder-arity-preflight-passed",
		"pre-migration-failure-previous-workload-restored",
		"immediately before migrator",
		"immediately after migrator",
		"migration-started",
		"MIGRATION_OVERALL_TIMEOUT=10m",
		"MIGRATION_CONNECT_TIMEOUT=10s",
		"MIGRATION_DDL_LOCK_TIMEOUT=30s",
		"MIGRATION_STATEMENT_TIMEOUT=5m",
		"MIGRATION_UNLOCK_TIMEOUT=10s",
		"REQUIRED_BYTES=$((MIN_FREE + FIXED + 100000 * WAL_PER_ROW))",
		"postgres-migration-preflight-passed",
		".adalqarau-15m-peak-wal-delta-bytes",
		"pg_ls_waldir",
		"pg_replication_slots",
		"pg_stat_archiver",
		"forward-recover-backend.sh",
		"forward-recovery-required-old-image-fenced",
		"refusing to restart the older workload",
	} {
		if !strings.Contains(deploymentFence, required) {
			t.Fatalf("backend deploy is missing old-binary fence %q", required)
		}
	}
	for _, required := range []string{
		"100000 * packet_wal_bytes_per_output_row",
		"10-minute overall, 5-minute statement, 30-second DDL lock, 10-second connect, or 10-second unlock timeout",
		"2h45 processing windows every six hours under a 3h job timeout",
		"60,798 serialized advisory-lock transactions",
		"Analytics is invoked only after the generation has been published",
	} {
		if !strings.Contains(runbook, required) {
			t.Fatalf("joint-bidder runbook is missing exact operational assertion %q", required)
		}
	}
	for _, required := range []string{"schedule: \"0 30 2,8,14,20 * * *\"", "timeout: \"3h\"", "processing_window: \"2h45m\"", "joint_bidders_analytics_refresh_enabled: true"} {
		if !strings.Contains(backendConfig, required) {
			t.Fatalf("joint-bidder cron config is missing resumable window assertion %q", required)
		}
	}
	if strings.Contains(backendConfig, "process_analytics:") {
		t.Fatal("retired standalone process_analytics cron config is still present")
	}
	for _, stale := range []string{"15-minute statement", "30-minute lock timeout", "50000 * packet_wal_bytes_per_output_row"} {
		if strings.Contains(runbook, stale) {
			t.Fatalf("joint-bidder runbook retains stale operational claim %q", stale)
		}
	}
}

func TestJointBidderArityPreflightExecutableFixtures(t *testing.T) {
	t.Parallel()

	check := filepath.Join("..", "..", "..", "..", ".github", "scripts", "check-joint-bidder-arity-preflight.sh")
	for _, fixture := range []struct {
		name        string
		result      string
		wantFailure bool
	}{
		{name: "pass", result: "12|8|0|0|0\n"},
		{name: "ambiguous", result: "12|8|1|0|0\n", wantFailure: true},
		{name: "missing", result: "12|8|0|1|0\n", wantFailure: true},
		{name: "active journal", result: "12|8|0|0|1\n", wantFailure: true},
		{name: "malformed", result: "12|8|0|0\n", wantFailure: true},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			resultPath := filepath.Join(t.TempDir(), "preflight.txt")
			if err := os.WriteFile(resultPath, []byte(fixture.result), 0o600); err != nil {
				t.Fatalf("write arity preflight fixture: %v", err)
			}
			err := exec.Command("bash", check, resultPath).Run()
			if (err != nil) != fixture.wantFailure {
				t.Fatalf("arity preflight error = %v, want failure %t", err, fixture.wantFailure)
			}
		})
	}
}

func TestBackendWriterFenceExecutableFixtures(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	fakeDocker := filepath.Join(tmp, "docker")
	fixture := `#!/usr/bin/env bash
set -eu
if [ "$1" = ps ]; then
  count=0; [ ! -f "$FIXTURE_REMOVED_FILE" ] || count=$(cat "$FIXTURE_REMOVED_FILE")
  limit=1; [ "${FIXTURE_RESTART:-}" != yes ] || limit=2
  [ "$count" -ge "$limit" ] || printf 'fixture-container\n'
  exit 0
fi
if [ "$1" = stop ]; then exit 0; fi
if [ "$1" = rm ]; then
  count=0; [ ! -f "$FIXTURE_REMOVED_FILE" ] || count=$(cat "$FIXTURE_REMOVED_FILE")
  echo $((count+1)) > "$FIXTURE_REMOVED_FILE"
  exit 0
fi
if [ "${FIXTURE_INSPECT_FAIL:-}" = yes ]; then exit 3; fi
format=$3
case "$format" in
  *com.docker.compose.service*) printf '%s\n' "${FIXTURE_SERVICE:-other}" ;;
  *'.Image'*) printf '%s\n' "${FIXTURE_IMAGE:-sha256:candidate}" ;;
  *'.Path'*) printf '%s\n' "${FIXTURE_EXECUTABLE:-/usr/bin/sleep [\"infinity\"]}" ;;
  *'.Config.Env'*) printf '%b' "${FIXTURE_ENV:-FIRST=value\\nSECOND=value\\n}" ;;
  *'.State.Status'*) printf '%s\n' "${FIXTURE_STATE:-running false}" ;;
  *) exit 2 ;;
esac
`
	if err := os.WriteFile(fakeDocker, []byte(fixture), 0o755); err != nil {
		t.Fatalf("write fake docker: %v", err)
	}
	fence := filepath.Join("..", "..", "..", "..", ".github", "scripts", "assert-no-backend-writers.sh")
	tests := []struct {
		name        string
		env         []string
		wantFailure bool
	}{
		{name: "harmless", wantFailure: false},
		{name: "stopped saved image removed", env: []string{"FIXTURE_IMAGE=sha256:previous", "FIXTURE_STATE=exited false"}, wantFailure: false},
		{name: "saved image id removed", env: []string{"FIXTURE_IMAGE=sha256:previous"}, wantFailure: false},
		{name: "digest alias removed", env: []string{"FIXTURE_IMAGE=sha256:previous"}, wantFailure: false},
		{name: "compose service removed", env: []string{"FIXTURE_SERVICE=adalqarau"}, wantFailure: false},
		{name: "semantic executable wrapper removed", env: []string{"FIXTURE_EXECUTABLE=/bin/sh [\"-c\",\"exec /app/adalqarau-sync-worker\"]"}, wantFailure: false},
		{name: "first environment role removed", env: []string{"FIXTURE_ENV=ADALQARAU_PROCESS_ROLE=cron-runner\\nOTHER=value\\n"}, wantFailure: false},
		{name: "writer restart attempt removed again", env: []string{"FIXTURE_SERVICE=adalqarau", "FIXTURE_RESTART=yes"}, wantFailure: false},
		{name: "inspection failure", env: []string{"FIXTURE_INSPECT_FAIL=yes"}, wantFailure: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			removedFile := filepath.Join(tmp, strings.ReplaceAll(test.name, " ", "-")+".removed")
			command := exec.Command("bash", fence, "sha256:previous", "fixture")
			command.Env = append(os.Environ(), "PATH="+tmp+":"+os.Getenv("PATH"), "FIXTURE_REMOVED_FILE="+removedFile)
			command.Env = append(command.Env, test.env...)
			err := command.Run()
			if (err != nil) != test.wantFailure {
				t.Fatalf("fence error = %v, want failure %t", err, test.wantFailure)
			}
		})
	}
}

func TestAdminJointBidderEventsPartitionLatestByArity(t *testing.T) {
	t.Parallel()

	query := readSchemaFile(t, filepath.Join("..", "..", "queries", "admin.sql"))
	for _, required := range []string{
		"ie.joint_bidder_arity",
		"ie2.joint_bidder_arity IS NOT DISTINCT FROM ie.joint_bidder_arity",
	} {
		if !strings.Contains(query, required) {
			t.Fatalf("admin activity query is missing %q", required)
		}
	}
}
