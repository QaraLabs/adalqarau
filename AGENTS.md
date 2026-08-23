# Repository agent guide

These instructions apply to the whole repository. A closer `AGENTS.md` takes
precedence for its subtree.

Read [`README.md`](README.md) for setup and commands and [`CONTEXT.md`](CONTEXT.md)
for domain language and system invariants before making meaningful changes.

## Priorities

1. Preserve security, authorization, data integrity, and explainability.
2. Make the smallest complete change at the shared root cause.
3. Follow existing package boundaries and local patterns.
4. Keep generated output reproducible through repository commands.

Risk indicators are analytical signals, never legal findings. Region and role
access must come from authenticated context, not trusted request fields.

## Working rules

- Inspect callers and adjacent implementations before editing.
- Preserve unrelated worktree changes and never expose secrets or private data.
- Do not add compatibility paths, abstractions, dependencies, or configuration
  for hypothetical future needs.
- Prefer existing project dependencies, then platform or standard-library
  features. Explain any new dependency in the change.
- Keep comments for intent, invariants, and non-obvious constraints. Protobuf
  comments are public API documentation.
- Never hand-edit generated code under `src/backend/internal/pb`, generated sqlc
  files under `src/backend/internal/db`, `src/frontend/proto`, or
  `src/frontend/src/paraglide`.
- Do not add AI attribution, generated-by footers, or co-author trailers.

Project skills live under `.agents/skills`. Use only the skill that matches the
task; the repository and its nearest `AGENTS.md` remain the source of truth when
generic skill examples differ from this project.

## Architecture boundaries

- `src/protobuf` defines shared API contracts.
- `src/backend/internal/model` owns domain types and policy.
- `src/backend/internal/service` owns use cases and outbound ports.
- `src/backend/internal/app` adapts Connect requests and protobuf messages.
- `src/backend/internal/repository` and `internal/adapter` implement outbound
  persistence and integrations.
- `src/backend/internal/bootstrap` and `cmd` compose processes; core packages
  must not depend on them.
- `src/frontend/src/shared/api` owns reusable API calls and query keys.
- `src/frontend/src/routes` owns route composition; route-local components stay
  local until reused.
- `src/frontend/src/components/ui` contains shadcn primitives and direct
  extensions, not domain components.

Keep business rules out of transport handlers, database mapping, and visual
components. Extend the existing owner of a concern instead of creating a
parallel path.

## Tooling and generated files

Run repository commands from the root inside `nix develop`. Do not install Go
tooling with `go get` or `go install`.

```bash
just generate
just format
just lint
just test
just build
```

Use `just --list` for scoped commands. After changing protobuf, sqlc queries,
migrations, service interfaces, or generation inputs, run the corresponding
generation command before verification.

When updating project skills, use their lock-aware CLI and review the resulting
diff. Keep stack-specific and project workflow skills; remove generic bundles
that only duplicate this guide.

## Language-specific rules

### Go

- Return and wrap errors with operation context; do not log and return the same
  error.
- Pass `context.Context` through I/O and service boundaries.
- Keep `cmd/*` thin and put wiring in `internal/bootstrap`.
- Prefer table-driven tests when several cases exercise the same behavior.

### TypeScript and React

- Keep TypeScript strict; avoid `any`, casts that only hide type errors, and
  handwritten DTOs when generated types exist.
- Use TanStack Query for server state and TanStack Form with shared shadcn field
  primitives for forms.
- Keep navigation at the call site and compose visible content as children.
- Localize user-facing strings through Paraglide messages.
- Preserve accessibility, responsive overflow behavior, and keyboard-visible
  interactions.

### Protobuf and migrations

- Evolve `v1` contracts additively. Never reuse removed field numbers or names.
- Run breaking checks against `trunk`.
- Released migrations are forward-only and immutable.
- Use `TEXT` for text columns and concurrent-index annotations where required.
- Authentication, migration, and public-route changes require broader checks.

## Verification

Start narrow, then expand with risk:

| Change | Minimum verification |
| --- | --- |
| Documentation or agent instructions | links/commands inspection and formatter/checker if available |
| Small backend logic | targeted `go test` |
| Backend behavior or dependencies | `just backend-test` and `just backend-lint` |
| Frontend component or hook | `just frontend-type-check` |
| Frontend route, API, or dependencies | type-check, lint, format-check, and build |
| Protobuf or shared contract | `just generate`, backend lint, frontend type-check |
| Auth, migration, concurrency, or release path | relevant tests, lint, build, and race/integration checks |

Run `just format` before handoff after editing source files. If a required check
cannot run, state why and identify the remaining risk.

## Git and contributions

- `trunk` is the development branch.
- Use Conventional Commits with a focused scope such as `backend`, `frontend`,
  `protobuf`, `docs`, or `ci`; release-please depends on them.
- Never rewrite or discard unrelated work unless explicitly requested.
- External code contributions require the policy in [`CONTRIBUTING.md`](CONTRIBUTING.md).
- Deployment is a separate, explicitly authorized operation; use the project
  deploy skill when requested.
