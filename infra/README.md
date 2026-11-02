# Self-hosting the backend stack

This directory contains the Docker Compose backend stack used by AdalQarau. It
is a reference for operators who want to run the service on a single Docker
host; the frontend is built and deployed separately.

For local backend development, use
[`src/backend/docker-compose.yaml`](../src/backend/docker-compose.yaml) instead.

## Contents

- `docker-compose.yml` runs the backend, PostgreSQL, PgBouncer, RustFS, and
  the analytics service with its ClickHouse server;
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
- generate `ANALYTICS_AUTH_TOKEN` (at least 32 characters) and
  `ANALYTICS_CLICKHOUSE_PASSWORD`; the analytics service refuses to start without a token.

The checked-in production image name uses the project's local-registry tag so
existing deployments retain their current behavior. Other operators can build
and tag the same image locally without editing Compose, using the version
`docker-compose.yml` names:

```bash
docker build -t localhost:5000/adalqarau-backend:<version> \
  -f src/backend/Dockerfile .
```

Render the model before starting it. Bring up dependencies, apply forward-only
migrations, and only then start the runtime:

```bash
cd infra
cp -R ../src/backend/clickhouse ./clickhouse
docker compose --env-file .env config --quiet
docker compose --env-file .env up -d db pgbouncer rustfs clickhouse analytics
docker compose --env-file .env --profile migrations run --rm migrator
docker compose --env-file .env up -d adalqarau
docker compose ps
```

## Analytics service

The analytics service holds the procurement facts in ClickHouse, computes every indicator, and
serves both to the API, which
does not start without it (`ANALYTICS_URL`, `http://analytics:7100` by default). The
API sends every fact it fetches to the analytics service and the nightly pipeline publishes an
analytics build, which pages and exports read. See the [analytics service guide](../src/backend/internal/analytics/README.md).

ClickHouse defaults to a 3 GiB container (`CLICKHOUSE_MEMORY_LIMIT`, which the
example environment sets to 4 GiB) and caps its own server memory at 80% of
it. Neither service publishes a port. The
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
Named Docker volumes alone are not a portable backup. The dumps above do not
contain what the application reads as procurement facts: those live in
ClickHouse, in the `clickhouse_data` volume, which needs a backup of its own.

For an upgrade, preserve the reviewed `.env`, pull or build the exact target
images, stop the application writer, run the target migrator, and then start
the new runtime. Migrations are forward-only: rolling the container image back
does not reverse the database schema. Restore into a separate instance and
validate it before switching traffic when a database rollback is required.

Exports use RustFS through its S3-compatible API in single-node, single-disk
mode.

The production deployment steps live in
[`backend-docker.yml`](../.github/workflows/backend-docker.yml), which is
rendered by hand when GitHub Actions cannot run it. The repository
intentionally contains no host cleanup daemon or separate staging topology.

See the root [README](../README.md), [security policy](../SECURITY.md), and
[license](../LICENSE) before exposing an instance publicly.
