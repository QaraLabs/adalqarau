-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
  v_job_name text;
  job_names text[] := ARRAY[
    'cleanup-expired-cache',
    'cleanup-job-telemetry',
    'refresh-mv-company-risk'
  ];
BEGIN
  FOREACH v_job_name IN ARRAY job_names LOOP
    IF EXISTS (
      SELECT 1
      FROM cron.job
      WHERE jobname = v_job_name
    ) THEN
      PERFORM cron.unschedule(v_job_name);
    END IF;
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
