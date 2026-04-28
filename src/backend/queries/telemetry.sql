-- name: GetLastCompletedJobTime :one
SELECT end_time
FROM job_telemetry
WHERE job_name = $1 AND status = 'completed'
ORDER BY end_time DESC
LIMIT 1;
