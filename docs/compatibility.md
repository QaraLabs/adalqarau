# Compatibility policy

AdalQarau versions its backend and frontend independently. A component release
uses semantic versioning, while a protobuf package suffix such as `v1` denotes
the API compatibility line and does not equal the backend release number.

## Protobuf and HTTP

Released `v1` contracts evolve additively:

- add fields with new field numbers;
- never renumber an existing field;
- reserve both the number and name of a removed field;
- add enum values without changing existing numeric values;
- keep `*_UNSPECIFIED = 0` as the enum default;
- do not rename packages, services, RPCs, or annotated HTTP routes in place;
- retain deprecated fields while supported clients may still send or read
  them;
- treat changes to required behavior, authorization, filtering, sorting,
  pagination, or error semantics as contract changes even when the wire schema
  is unchanged.

Buf uses its `FILE` breaking-change policy. Check a branch against the public
base branch with:

```bash
buf breaking src/protobuf --against '.git#branch=trunk,subdir=src/protobuf'
```

Run `just generate` as well: a schema can be wire-compatible while still
requiring coordinated backend or frontend work. An intentionally incompatible
surface belongs in a new API package such as `v2` and needs a documented client
migration path.

## Authentication and authorization

All product RPCs are authenticated. Authorization is derived from the verified
session context; region or role fields supplied by a caller are never trusted.
Changes that expose previously protected data or broaden an ordinary user's
effective region are security-sensitive, not routine additive changes.

## Database migrations

Goose migrations under `src/backend/migrations` are timestamped, forward-only,
and append-only after release. Never edit, reorder, or remove a released
migration. Add a new migration to correct a deployed schema, including when an
older migration has a `Down` section.

The migrator uses a database-backed session lock and applies pending migrations
before the new workload starts. Once a forward migration begins, deployment
recovery must not assume that an older binary remains schema-compatible. Schema
changes therefore need a rollout order that keeps the current and candidate
application behavior safe at every intended boundary.

## Support promises

The project currently supports the versions pinned by the repository's Nix
flake, lockfiles, Go module, and container manifests. These pins are the tested
matrix; unpinned tool or database versions are not an implied support promise.
Any broader compatibility window should be added only with CI coverage.
