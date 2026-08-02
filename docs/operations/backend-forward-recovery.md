# Backend forward recovery after migration start

The `migration-started` deployment marker is the point of no return. Once it exists, the pre-migration backend image must not be restarted because database migrations are forward-only. Recovery uses the original candidate image or an explicitly supplied newer compatible image:

```bash
.github/scripts/forward-recover-backend.sh \
  /home/vm/adalqarau/.adalqarau-deploy-backup-RUN_ID \
  /home/vm/adalqarau/docker-compose.yml \
  /home/vm/adalqarau \
  localhost:5000/adalqarau-backend:CANDIDATE_OR_NEWER
```

The script rejects the previous image by both saved reference and image ID, fences all backend writers, reruns the idempotent bounded migrator with the deployment timeouts, starts only the candidate-or-newer workload, and requires three stable health checks without a restart. Keep the backup directory and rollback tag until recovery succeeds.

Before migration, operators must supply a recorded peak WAL-byte delta measured over at least 15 minutes and the configured storage reserve to `postgres-migration-preflight.sh`. The preflight verifies PostgreSQL 18, configuration parsing, expected values and contexts, restart state, actual WAL bytes, replication-slot retention/status, archiver failure/backlog state, filesystem plus PGDATA capacity, and an exact applied prefix of the migrations in the candidate checkout. Any stale, missing, duplicate, rolled-back, or extra version stops recovery without changing metadata.

PostgreSQL must remain on the compose-pinned official PostgreSQL 18.4 digest. Deployment pulls that exact digest before touching the database. Pre-migration rollback restores the backed-up compose image and configuration; it never removes or recreates the existing data volume.

Timing a complete migration against a current, production-sized live clone is a deployment precondition. The measured clone run must fit inside the existing migration and deployment timeouts with operational headroom. Do not increase or weaken timeouts to make an unmeasured migration pass; postpone deployment until clone timing and the 15-minute WAL peak are recorded.
