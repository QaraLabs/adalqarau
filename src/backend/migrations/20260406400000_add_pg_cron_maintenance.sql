-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS pg_cron;

SELECT cron.schedule(
    'cleanup-expired-cache',
    '*/15 * * * *',
    $$DELETE FROM cache WHERE expires_at < now()$$
);

SELECT cron.schedule(
    'cleanup-job-telemetry',
    '0 3 * * *',
    $$DELETE FROM job_telemetry WHERE created_at < now() - INTERVAL '30 days'$$
);

SELECT cron.schedule(
    'refresh-mv-company-risk',
    '0 */12 * * *',
    $$REFRESH MATERIALIZED VIEW CONCURRENTLY mv_company_risk$$
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT cron.unschedule('refresh-mv-company-risk');
SELECT cron.unschedule('cleanup-job-telemetry');
SELECT cron.unschedule('cleanup-expired-cache');
-- +goose StatementEnd
