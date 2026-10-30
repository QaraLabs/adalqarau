-- +goose Up
-- Argus computes and serves every indicator, score, and analytics read, so
-- PostgreSQL keeps none of them. The end-to-end harness these tables belonged
-- to is gone as well; nothing has read or written them since it was removed.

DROP TRIGGER IF EXISTS unload_requests_validate_e2e_provenance ON unload_requests;
DROP TRIGGER IF EXISTS users_e2e_binding_constraint ON users;

ALTER TABLE unload_requests
    DROP CONSTRAINT IF EXISTS unload_requests_e2e_run_actor_fk,
    DROP CONSTRAINT IF EXISTS unload_requests_e2e_provenance_chk,
    DROP COLUMN IF EXISTS e2e_run_id,
    DROP COLUMN IF EXISTS e2e_actor_id;

DROP SCHEMA IF EXISTS indicators CASCADE;
DROP SCHEMA IF EXISTS partnerships CASCADE;

DROP MATERIALIZED VIEW IF EXISTS analytics_company_regional_risk_history;
DROP MATERIALIZED VIEW IF EXISTS analytics_company_regional_risk;
DROP MATERIALIZED VIEW IF EXISTS analytics_company_regional_signals;
DROP MATERIALIZED VIEW IF EXISTS mv_company_risk_trend;
DROP MATERIALIZED VIEW IF EXISTS mv_company_risk;

DROP TABLE IF EXISTS
    analytics_company_indicator_counts,
    analytics_company_indicator_yearly_counts,
    analytics_company_risk_monthly,
    analytics_company_risk_yearly,
    analytics_high_risk_cobidders,
    analytics_indicators_by_region,
    analytics_indicators_by_year,
    analytics_market_stats,
    analytics_participant_distribution,
    analytics_partnership_by_trade_method,
    analytics_regional_trends,
    analytics_tender_competition,
    suspicious_contract_score_history,
    suspicious_contract_scores,
    suspicious_recalculation_state,
    indicator_weights,
    clickhouse_module_routes,
    clickhouse_generations,
    e2e_company_reports,
    e2e_login_rate_limits,
    e2e_test_objects,
    e2e_test_run_leases,
    e2e_test_sessions,
    e2e_test_runs,
    e2e_test_suite_owner,
    e2e_test_credentials;

DROP FUNCTION IF EXISTS sync_indicator_trade_method_id();
DROP FUNCTION IF EXISTS validate_e2e_provenance();
DROP FUNCTION IF EXISTS enforce_e2e_principal_singleton_binding();
DROP FUNCTION IF EXISTS claim_e2e_test_suite_owner(uuid, integer, interval);
DROP FUNCTION IF EXISTS heartbeat_e2e_test_suite_owner(uuid, integer, interval);
DROP FUNCTION IF EXISTS release_e2e_test_suite_owner(uuid, integer);
DROP FUNCTION IF EXISTS start_e2e_run_recovery(uuid, integer);
DROP FUNCTION IF EXISTS complete_e2e_run_recovery(uuid, integer);
DROP FUNCTION IF EXISTS rollback_e2e_run_business_state(uuid, integer);
DROP FUNCTION IF EXISTS e2e_begin_mutation(uuid);

-- +goose Down
-- Intentionally irreversible: Argus owns this data and git history owns the
-- definitions.
SELECT 1;
