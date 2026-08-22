# AGENTS.md

Instructions for AI agents working in this repository. Prefer the closest
`AGENTS.md` to the files you edit.

Read `README.md` for the project overview, repository layout, local setup, and
command reference.

## Working rules

- Inspect existing code before editing and follow local patterns.
- Make the smallest correct change that solves the task.
- Preserve unrelated dirty worktree changes.
- Do not hand-edit generated files. Regenerate them through `just`.
- Do not add AI attribution, generated-by footers, or co-author trailers.
- Do not expose secrets from `.env`, tokens, credentials, private keys, or config.

## Coding preferences (general)

- Keep things simple. Channel YAGNI energy unless told otherwise.
- Keep components modular and concerns clearly separated.
- Take advantage of type safety.
- Treat the prompt as the specification. Verify assumptions against the repository.
- Use established project dependencies before writing custom code or adding packages.
- Make durable architectural decisions. Do not add a temporary path intended to be
  replaced later.
- Comment intent, constraints, and non-obvious behavior. Keep comments in sync with
  code changes. Protobuf comments are API documentation, so keep them useful.
- Be careful with destructive actions the user did not explicitly request.
- Propose bold ideas when they can meaningfully benefit the work.
- Do not preserve backward compatibility unless the task requires it. Remove obsolete
  paths instead of adding compatibility layers, fallbacks, or migrations.
- Do not create endless smoke or regression tests for feature deletions. Keep tests
  focused.

## Coding preferences (TypeScript)

- Avoid `any`. Prefer inferred types so the system adapts to changes without requiring
  edits everywhere.
- Avoid one-line functions that only wrap a cast.
- Unless the project specifies otherwise, prefer pnpm, Vite, React, and Tailwind CSS.
- For more complex web applications, consider TanStack Query, TanStack Start or
  TanStack Router for SPAs, and Zod.

## Coding preferences (frontend)

- Follow shadcn spacing, typography, and component structure while adapting to the
  local UI kit.
- Keep the visual hierarchy restrained. Use sentence case, avoid decorative gradients,
  and prefer layout, spacing, and separators over excessive or nested cards. Depart
  only when the product's established visual language requires it.
- Keep `src/components/ui/*` for shadcn primitives and direct extensions. Use
  `shadcn add` before creating a primitive manually, import primitives directly, and
  do not re-export them through app helpers.
- Prefer compound components. Compose visible content as children instead of passing
  JSX, labels, or icons through props.
- Keep navigation at the call site. Compose TanStack `Link` with `asChild`; do not pass
  routes into presentational components or create `LinkButton`.
- Keep route-local components local only while they belong to one route subtree.
- Use `src/components/ui/page.tsx` for page primitives, headers, labels, subtitles,
  and actions.
- Use the shared loading and error components. Render shadcn empty-state primitives
  directly.
- Use shadcn `Field` primitives for form layout.
- Put non-visual formatting and grouping helpers in `src/lib/*`.
- Do not add fake controls or interactions that are purely decorative.

## Verification

Run repository commands from the root inside `nix develop` unless a nested
`AGENTS.md` says otherwise. Do not install repository tooling with `go get` or
`go install`.

- Start with the narrowest useful check, then run broader checks when contracts,
  shared behavior, migrations, auth, or release-sensitive paths changed.
- Run `just format` before handoff when files were edited.
- After `.proto` edits, run `just generate` and verify both backend and frontend
  call sites.
- If a required check cannot be run, state the reason and the residual risk.

## Git

- Release-please only picks up Conventional Commits.
- Use scopes that match the changed area: `backend`, `frontend`, `protobuf`,
  `docs`, `ci`, or another clear repository scope.
- Useful types: `feat`, `fix`, `perf`, `refactor`, `build`, `chore`, `ci`,
  `docs`, `test`, `style`.
- Never use destructive git commands or revert unrelated changes unless the user
  explicitly asks.

## Deployment notes

- `trunk` is the development branch.
- `frontend-production` and `backend-production` trigger deploys on push.
- Manual backend deploy, when explicitly requested, runs the bounded locked migrator first and replaces only the API workload. It does not pull or recreate mutable `pgbouncer:latest`:

```bash
ssh aq 'cd ~/adalqarau && exec 9>/run/lock/adalqarau-docker-maintenance.lock && flock -w 1800 9 && docker compose --project-directory ~/adalqarau -f docker-compose.yml --profile migrations pull migrator adalqarau && docker compose --project-directory ~/adalqarau -f docker-compose.yml --profile migrations run --rm --no-deps migrator && docker compose --project-directory ~/adalqarau -f docker-compose.yml up -d --no-deps --no-build adalqarau'
```
