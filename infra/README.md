# Self-hosting the backend stack

This directory contains the Docker Compose backend stack used by AdalQarau. It
is a reference for operators who want to run the service on a single Docker
host; the frontend is built and deployed separately.

For local backend development, use
[`src/backend/docker-compose.yaml`](../src/backend/docker-compose.yaml) instead.

## Contents

- `docker-compose.yml` runs the backend, PostgreSQL, PgBouncer, RustFS, and
  the Argus data service with its ClickHouse server;
- `postgres/init/` creates the additional Authula database on a fresh cluster;
- `postgres/postgresql.conf` contains the PostgreSQL settings mounted by
  Compose.

Create a private `.env` beside the Compose file from the documented backend
template. Never commit credentials or reuse the example placeholders.

```bash
cp src/backend/.env.example infra/.env
chmod 600 infra/.env
```

For a public deployment, set `ENVIRONMENT=production` and replace all
`replace-with-...` values. In particular:

- obtain `GZ_TOKEN` from the GosZakup Open API provider and, when supplied,
  record its expiry as `GZ_TOKEN_EXPIRES_AT` (`YYYY-MM-DD` or RFC3339);
- create a Google OAuth web client and register
  `https://<api-host>/api/auth/oauth2/callback/google` as an authorized redirect
  URI;
- set `AUTHULA_BASE_URL` to that public HTTPS API origin and
  `AUTHULA_FRONTEND_URL` to the frontend origin;
- set `ADMIN_EMAIL` to the Google identity that should receive the initial
  administrator role;
- generate independent high-entropy values for the database, JWT, Authula, and
  RustFS secrets;
- set `RUSTFS_PUBLIC_URL` to the browser-reachable HTTPS storage origin used to
  issue short-lived presigned download URLs; do not make the bucket public.
- generate `ARGUS_AUTH_TOKEN` (at least 32 characters) and
  `ARGUS_CLICKHOUSE_PASSWORD`; Argus refuses to start without a token.

The checked-in production image name uses the project's local-registry tag so
existing deployments retain their current behavior. Other operators can build
and tag the same image locally without editing Compose:

```bash
docker build -t localhost:5000/adalqarau-backend:2.14.5 \
  -f src/backend/Dockerfile .
```

Render the model before starting it. Bring up dependencies, apply forward-only
migrations, and only then start the runtime:

```bash
cd infra
cp -R ../src/backend/clickhouse ./clickhouse
docker compose --env-file .env config --quiet
docker compose --env-file .env up -d db pgbouncer rustfs clickhouse argus
docker compose --env-file .env --profile migrations run --rm migrator
docker compose --env-file .env up -d adalqarau
docker compose ps
```

## Argus

Argus computes the analytics in ClickHouse and serves them to the API. It is
inert until `ARGUS_URL=http://argus:7100` is set for the API: from then on the
API mirrors every saved fact to Argus and the nightly pipeline publishes an
Argus build. `ARGUS_READ_MODULES` then chooses which reads come from Argus;
removing a name and restarting the API moves that read back to PostgreSQL.
Import the history PostgreSQL already holds with
[`backfill_from_postgres.sql`](../src/backend/scripts/argus/backfill_from_postgres.sql)
before routing any module. See the
[Argus guide](../src/backend/internal/argus/README.md).

ClickHouse defaults to a 3 GiB container (`CLICKHOUSE_MEMORY_LIMIT`) and caps
its own server memory at 80% of it. Neither service publishes a port. The
deployment workflow copies `src/backend/clickhouse` into `clickhouse/` beside
the Compose file and starts both services after migrations, before the API.

Terminate TLS at a reverse proxy and expose only the API, frontend, and the
RustFS public endpoint. PostgreSQL, PgBouncer, and the RustFS console should not
be internet-facing. The example environment binds every published container
port to loopback. If the reverse proxy runs on another host, change
`HOST_BIND_ADDRESS` only together with firewall rules that allow the intended
source addresses.

## Frontend

The frontend targets Cloudflare Workers and is intentionally not part of the
backend Compose lifecycle. Configure Wrangler with a Cloudflare account, then
build and deploy it with the public API origin:

```bash
cd src/frontend
pnpm install --frozen-lockfile
API_BASE_URL=https://api.example.org \
  VITE_API_BASE_URL=https://api.example.org \
  pnpm deploy
```

Register the deployed frontend origin in `AUTHULA_FRONTEND_URL` and the Google
OAuth configuration. Operators using another frontend runtime must adapt the
TanStack Start deployment target; the backend API remains the same.

## Backup and upgrades

Create both application and Authula database dumps before every upgrade:

```bash
mkdir -p backups
docker compose --env-file .env exec -T db \
  sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' \
  > backups/adalqarau.dump
docker compose --env-file .env exec -T db \
  sh -c 'pg_dump -U "$POSTGRES_USER" -d authula -Fc' \
  > backups/authula.dump
```

Back up the RustFS bucket with an S3-compatible client and verify that the
database dumps and exported objects can be restored into an isolated instance.
Named Docker volumes alone are not a portable backup.

For an upgrade, preserve the reviewed `.env`, pull or build the exact target
images, stop the application writer, run the target migrator, and then start
the new runtime. Migrations are forward-only: rolling the container image back
does not reverse the database schema. Restore into a separate instance and
validate it before switching traffic when a database rollback is required.

Exports use RustFS through its S3-compatible API in single-node, single-disk
mode.

Release automation lives in
[`backend-docker.yml`](../.github/workflows/backend-docker.yml). The repository
intentionally contains no host cleanup daemon or separate staging topology.

See the root [README](../README.md), [security policy](../SECURITY.md), and
[license](../LICENSE) before exposing an instance publicly.
