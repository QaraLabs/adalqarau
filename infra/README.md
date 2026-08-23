# Self-hosting

This directory contains the minimal Docker Compose deployment used by
AdalQarau. It is a reference for operators who want to run the application on a
single Docker host; adapt resource limits, TLS, backups, and secret management
to your environment.

For local backend development, use
[`src/backend/docker-compose.yaml`](../src/backend/docker-compose.yaml) instead.

## Contents

- `docker-compose.yml` runs the backend, PostgreSQL, PgBouncer, ClickHouse, and
  RustFS;
- `postgres/init/` creates the additional Authula database on a fresh cluster;
- `postgres/postgresql.conf` contains the PostgreSQL settings mounted by
  Compose.

Create a private `.env` beside the Compose file and provide every required
value. Never commit credentials. Images are pinned in the Compose definition so
upgrades remain explicit and reviewable.

```bash
docker compose config
docker compose up -d
docker compose ps
```

Exports use RustFS through its S3-compatible API in single-node, single-disk
mode. Back up the RustFS and database volumes before upgrades; named volumes are
not source-controlled.

Release automation lives in
[`backend-docker.yml`](../.github/workflows/backend-docker.yml). The repository
intentionally contains no host cleanup daemon or separate staging topology.

See the root [README](../README.md), [security policy](../SECURITY.md), and
[license](../LICENSE) before exposing an instance publicly.
