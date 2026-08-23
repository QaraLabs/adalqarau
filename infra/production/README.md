# Production infrastructure

This directory contains the only supported deployed environment for AdalQarau. The repository does not define separate dev or staging deployments.

`src/backend/docker-compose.yaml` is a local development stack and is not a deployment environment.

## Canonical deployment

- `docker-compose.yml` — production Compose definition used by the backend deployment workflow.
- `postgres/` — PostgreSQL configuration and initialization mounted by production Compose.
- `.github/workflows/backend-docker.yml` — the single backend build and deployment workflow.

Production deployment is release-driven. Do not run repository scripts directly against production unless the relevant runbook explicitly requires it.

## Object storage

Production exports use the pinned RustFS service from `docker-compose.yml` in
single-node, single-disk mode. The application accesses it through the S3 API;
the deployment workflow provisions RustFS and verifies stable health before
starting a candidate backend. RustFS data and logs use separate named volumes.

## Docker cleanup

The `adalqarau-docker-cleanup*` files implement bounded cleanup of old build cache and unreferenced images. Containers and volumes are never pruned.

Validate and install from a trusted checkout:

```bash
infra/production/test-docker-cleanup.sh
infra/production/install-docker-cleanup.sh
```

Cleanup and deployment share `/run/lock/adalqarau-docker-maintenance.lock`. Automatic cleanup remains fail-closed until a successful deployment creates the readiness marker.

## ClickHouse generation operator

- `clickhouse-anomalous-generation.sh` runs the supported production generation operation.
- `test-clickhouse-anomalous-generation.sh` validates its safety contract.

The implementation shared by the operator currently lives under `infra/benchmark/clickhouse`; do not remove that subset while the production operator references it.
