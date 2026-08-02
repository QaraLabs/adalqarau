# Slim PostgreSQL control-plane drill

This operator prepares an isolated, fail-closed migration artifact. It does not
change production routing or delete data.

Run the inventory against the application database:

```bash
APPLICATION_DATABASE_URL='...' infra/production/slim-postgres-control-plane.sh inventory
```

Exit status `2` means cutover is blocked. The inventory checks the checked-in
runtime dependency catalog, missing allowlisted tables, foreign keys from the
control plane to excluded tables, and configured ClickHouse generations. Keep
[`slim-postgres-readiness.tsv`](../../infra/production/slim-postgres-readiness.tsv)
conservative: change a component to `clickhouse` only in the coordinated release
that removes its PostgreSQL runtime dependency.

After every gate is ready, create a mode-`0700` archive outside the repository:

```bash
APPLICATION_DATABASE_URL='...' AUTHULA_DATABASE_URL='...' \
  infra/production/slim-postgres-control-plane.sh archive /absolute/archive-dir
```

The application dump contains only the approved control-plane tables and owned
sequences. Authula and roles are separate. E2E ownership/provenance routines are
included with their owners and sensitive routine privileges preserved. The
manifest includes exact row counts, sequence state, readiness inventory and
SHA-256 checksums.

Review `roles.sql`, then restore into an internal Docker network on PostgreSQL
18. The drill publishes no host port, compares exact row counts and rejects bulk
tables:

```bash
CONFIRM_ROLES_REVIEWED=YES \
  infra/production/restore-slim-postgres-drill.sh /absolute/archive-dir
```

The container and internal network are removed on success or failure. This is a
restore drill only; production cutover still requires an explicit sign-off and
a second successful drill during the rollback window.
