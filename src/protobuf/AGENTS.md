# Protobuf Agent Instructions

Guidance for agents working in `src/protobuf/`.

## Scope

Protobuf contracts live under `src/protobuf/api`. Generated Go and TypeScript
code is consumed by backend and frontend, but generated output must not be
edited by hand.

## Layout

- `buf.yaml` defines the `buf.build/qaralabs/adalqarau-api` module.
- Package layout is `api/<domain>/v1/<domain>.proto`.
- Packages use `<domain>.v1`.
- Shared API types live in `shared.v1`.
- Backend generation is configured by `src/backend/buf.gen.yaml` and writes to
  `src/backend/internal/pb`.
- Frontend generation is configured by `src/frontend/buf.gen.yaml` and writes to
  `src/frontend/proto`.

## Minimal Commands

Run from the repository root:

```bash
pnpm generate             # regenerate backend and frontend code
pnpm backend:lint         # includes buf lint and protolint
pnpm frontend:type-check  # verifies frontend generated types still fit
```

For release-sensitive contract changes:

```bash
pnpm release
```

If dependencies in `buf.yaml` change:

```bash
cd src/protobuf
buf dep update
```

For a breaking-change check against `main`:

```bash
buf breaking src/protobuf --against '.git#branch=main,subdir=src/protobuf'
```

## Schema Conventions

- Use `syntax = "proto3";`.
- File paths, package names, and domain names should match.
- Services use `PascalCaseService`; RPCs use `PascalCase`.
- Request and response messages use `<RpcName>Request` and
  `<RpcName>Response`.
- Fields are `snake_case`; generated TypeScript becomes camelCase.
- Public REST routes use `google.api.http` annotations.
- Mark API semantics with `(google.api.field_behavior) = REQUIRED` or
  `OPTIONAL` when useful.
- Use `optional` only when presence matters.
- Enums must define an `*_UNSPECIFIED = 0` value.
- Add fields with the next available field number. Never renumber fields.
- Do not reuse removed field numbers or names; reserve both when removing.
- Prefer additive changes in `v1`; keep deprecated fields when compatibility is
  needed.
- Reuse `shared.v1` for pagination, page metadata, sorting, regions, users,
  suppliers, customers, and common contract shapes when applicable.
- Date representations are mixed in the current API. Match the surrounding file
  unless intentionally changing the contract.
- Validation annotations are not broadly used even though validation generation
  is wired; match existing style unless asked otherwise.

## After Proto Edits

- Run `pnpm generate`.
- Replace generated backend TODO stubs under `src/backend/internal/app/<domain>`
  or `src/backend/internal/<feature>` with real behavior when new RPCs are added.
- For a new service, check server setup and Connect/Vanguard registration in
  `src/backend/cmd/api/internal`.
- Update frontend API wrappers under `src/frontend/src/shared/api` and exports
  in `src/frontend/src/shared/api/proto.ts` when frontend code needs the new
  contract.
- Run at least `pnpm backend:lint` and `pnpm frontend:type-check` for
  non-trivial contract changes.
