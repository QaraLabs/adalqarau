package db

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func readSchemaFile(t *testing.T, path string) string {
	t.Helper()

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read schema file %s: %v", path, err)
	}

	return string(b)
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
