# Export staging lifecycle

Unload workers place ordinary temporary objects under `.staging/` and tag every temporary object with `adalqarau-staging=true`. At startup the backend preserves existing bucket lifecycle rules and reconciles two managed rules: a `.staging/` prefix rule and a tag rule for run-scoped E2E staging keys. They expire staging objects after `MINIO_STAGING_LIFECYCLE_DAYS` (default: 7); the prefix rule also aborts incomplete multipart uploads.

The MinIO application principal therefore requires `s3:GetLifecycleConfiguration` and `s3:PutLifecycleConfiguration` in addition to its object permissions. Startup fails closed if the lifecycle cannot be read or reconciled. Database-backed cleanup remains the primary cleanup path; the lifecycle is defense in depth for prolonged database/worker outages.

Before changing the bucket or credentials, verify that unrelated lifecycle rules remain present and that the managed rule has the configured retention and tag filter. Do not apply a broad prefix rule to `e2e/`, because that prefix also contains non-staging test artifacts managed by the E2E lifecycle journal.
