# Production infrastructure

This directory contains the only supported deployed environment for AdalQarau. The repository does not define separate dev or staging deployments.

`src/backend/docker-compose.yaml` is a local development stack and is not a deployment environment.

## Canonical deployment

- `docker-compose.yml` — production Compose definition used by the backend deployment workflow.
- `postgres/` — PostgreSQL configuration and initialization mounted by production Compose.
- `.github/workflows/backend-docker.yml` — the single backend build and deployment workflow.

Production deployment is release-driven through
`.github/workflows/backend-docker.yml`.

## Object storage

Production exports use the pinned RustFS service from `docker-compose.yml` in
single-node, single-disk mode. The application accesses it through the S3 API;
the deployment workflow provisions RustFS and verifies stable health before
starting a candidate backend. RustFS data and logs use separate named volumes.
