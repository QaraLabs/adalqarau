# Unload publication reconciliation

The unload worker emits one structured error event for every failed final-object reconciliation:

- `event=unload_publication_reconciliation_failed`
- `metric_name=unload_publication_reconciliation_failures_total`, `metric_value=1`
- `unload_id`, unload `state`, non-reversible `object_id`, `attempt_count`, `next_retry_at`, and bounded `error_kind`

Build the counter from `metric_name` and `metric_value`; do not use `unload_id` or `object_id` as metric labels. The event intentionally excludes bucket names, object keys, publication/lease tokens, request filters, URLs, credentials, and raw object-store errors.

## Alerts

Warn when 5 or more reconciliation failures occur in 15 minutes. Page when either an event reaches `attempt_count >= 4` or the admin unload status reports `publication_reconciliation_failed=true` with `publication_reconciliation_next_retry_at` overdue by 15 minutes. Group pages by service and environment rather than object or unload identifiers.

Retries use exponential backoff with equal jitter, starting between 30 and 60 seconds and capped between 30 and 60 minutes. Object-store copy, inspection, deletion, and other non-streaming adapter calls have a 15-second timeout per attempt and a capped jittered retry policy. Streaming uploads have a 30-minute whole-operation bound.

## Runbook

1. Open the admin unload list and record the unload ID, status, safe object ID, attempt count, and next retry. Do not copy request filters or result URLs into tickets.
2. Check worker health, database connectivity, and S3/MinIO health. Confirm the next retry is advancing and that the attempt count increments only when a cleanup claim is made.
3. For `committed_object_missing`, treat a completed unload as a data-integrity incident. Do not delete database state or manufacture an empty object; preserve evidence and regenerate through the normal unload workflow after root cause is known.
4. For `object_inspection_failed` or `object_deletion_failed`, restore object-store reachability and permissions. Use the safe object ID to correlate logs. If privileged storage inspection is required, keep bucket/key data in the approved secret-bearing operations channel, not application logs or general tickets.
5. For an uncommitted object, allow the worker to delete it after service recovery. Never manually delete a completed final object.
6. If the next retry is overdue, confirm the process-unload cron job is running and no stale cleanup lease is blocking claims. Restart or manually invoke jobs only through established production change procedures.
7. Resolve the alert only after the admin status clears `publication_reconciliation_failed` and the failure counter remains below the warning threshold for 15 minutes.
