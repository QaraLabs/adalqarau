# Analyst workflow archive and restore drill

The analyst workflow archive is a release gate for the later destructive
migration. It does not delete or modify database rows. Store it outside the
application host in an access-controlled, encrypted backup target because the
role dump and analyst comments are sensitive.

## Create and verify the archive

1. Stop the API, Authula writes, scheduler, sync workers, and export workers.
   Confirm that no database writers remain. Keep PostgreSQL and object storage
   running.
2. Create an empty directory owned by the operator with mode `0700`. Do not use
   a directory inside the repository or a container volume that deployment
   cleanup can remove.
3. Use connection URIs without embedded passwords. Supply credentials through
   `PGPASSFILE`, `PGPASSWORD`, or the standard PostgreSQL prompt.
4. Run:

   ```bash
   APP_DATABASE_URL='postgresql://user@host/app' \
   AUTHULA_DATABASE_URL='postgresql://user@host/authula' \
   PGPASSFILE='/secure/path/pgpass' \
   CONFIRM_WRITES_QUIESCED=YES \
   infra/production/archive-analyst-workflow.sh /secure/archive/adalqarau-workflow-YYYYMMDD

   infra/production/verify-analyst-workflow-archive.sh /secure/archive/adalqarau-workflow-YYYYMMDD
   ```

The archive contains complete application and Authula custom-format dumps,
roles, sequence state, normalized workflow CSV files, export-object metadata,
critical source/control row counts, exact counts for every Authula table,
migration head, and `SHA256SUMS`. An `INCOMPLETE` marker
means the run failed and must not authorize a destructive migration.

Copy the completed directory to the external backup target, verify its hashes
there, and retain the local copy until the restore drill succeeds.

## Verify export objects

`export_objects.csv` is the authoritative inventory captured with the workflow
snapshot. For every non-empty `bucket` and `object_key`, run the object store's
read-only stat operation, for example:

```bash
mc stat --no-color backup-alias/BUCKET/OBJECT_KEY
```

Record missing objects and reconcile them before proceeding. Do not use
`mc mirror --remove`, lifecycle changes, or any cleanup command during this
check. The current schema does not persist object size or ETag, so record both
from the stat result. A signed URL in the database is not proof that its object
still exists.

## Restore drill on isolated PostgreSQL 18

Use a fresh local PostgreSQL 18 instance isolated from production. Never point
these commands at production or an existing database.

1. Review `roles.sql`. Role password hashes remain sensitive, and the drill
   refuses to load it without explicit confirmation.
2. Run the one-shot drill. It verifies the archive, starts a uniquely named
   PostgreSQL 18 container with the production `pg_cron` extension on an
   internal Docker network with no published ports, restores roles and both
   databases, compares the migration head, row counts, and exact sequence state,
   then removes the container:

   ```bash
   CONFIRM_ROLES_REVIEWED=YES \
     infra/production/restore-analyst-workflow-drill.sh \
     /secure/archive/adalqarau-workflow-YYYYMMDD
   ```

   Do not create the application or Authula databases first. The custom dumps
   contain their original names and `pg_restore --create` creates them inside
   the fresh isolated cluster.

   By default the verified container and its anonymous data volume are removed.
   To retain the verified database for a local benchmark, set
   `KEEP_RESTORE_CONTAINER=YES`. The drill keeps it on the internal Docker
   network without publishing a port and prints the container name plus the
   exact cleanup command. Run snapshot extraction with `docker exec`; a failed
   or incomplete restore is always removed.
3. Start one isolated API instance with workers disabled. Verify an existing
   Google principal, the provisioned E2E Authula principal, users and roles,
   indicator list/count, and export metadata. Object checks remain read-only
   against the backup alias.
4. Save the drill date, PostgreSQL version, archive SHA-256, count comparison,
   login results, object inventory result, and operator approval in the change
   record.

The archive stores export-object metadata, not object bytes. Read-only object
existence checks are sufficient for the workflow-removal gate because that
migration does not modify object storage. Back up the objects separately if
recovery from an object-store loss is also required.

The destructive migration remains blocked if a hash differs, a dump cannot be
listed or restored, any required row count differs, an existing principal
cannot log in, an export object is missing without an accepted reconciliation,
or the archive is not held in the external protected target.

## Recovery ownership

The CSV files preserve analyst state for audit and targeted recovery; the
custom dumps are the source for full rollback. Do not import workflow CSV into
the read-only v2 database. Restore the complete verified dump in isolation,
extract the approved records, and apply a separately reviewed forward recovery
change.
