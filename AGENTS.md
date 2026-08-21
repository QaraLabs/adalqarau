# AGENTS.md

Instructions for AI agents working in this repository. Prefer the closest
`AGENTS.md` to the files you edit.

## Project

AdalQarau (`Адал Қарау`) is a Kazakhstan public procurement analysis system for
corruption-risk detection, analyst workflows, exports, and administration.

## Layout

- `src/backend/` - Go backend, Connect RPC/gRPC, REST transcoding, workers, jobs.
- `src/frontend/` - React/TanStack Start frontend.
- `src/protobuf/` - shared protobuf API contracts.
- `justfile` - canonical repository commands.

## Working Rules

- Inspect existing code before editing and follow local patterns.
- Make the smallest correct change that solves the task.
- Use GPT-5.3-Codex-Spark for routine tasks to conserve GPT-5.6 limits; reserve
  GPT-5.6 for work that needs deeper reasoning.
- Preserve unrelated dirty worktree changes.
- Do not hand-edit generated files. Regenerate them through `just`.
- Do not add dependencies unless they are necessary and consistent with the stack.
- Do not add AI attribution, generated-by footers, or co-author trailers.
- Do not expose secrets from `.env`, tokens, credentials, private keys, or config.
- In Go and TypeScript, do not add comments unless the logic is genuinely
  non-obvious. Protobuf comments are API documentation; keep them useful.

## Minimal Commands

Run from the repository root inside `nix develop` unless a nested `AGENTS.md`
says otherwise. Do not install repository tooling with `go get` or `go install`.

```bash
just generate  # after proto, sqlc, config, RPC, or generated type changes
just format    # before handoff when files were edited
just test      # backend unit tests
just lint      # backend, SQL, proto, and frontend lint
just build     # when runtime packaging or deploy risk changed
just release   # full pre-release check: generate, format, lint, test
```

Use narrower backend/frontend commands from local `AGENTS.md` files when they are
enough for the change.

## Verification

- Start with the narrowest useful check, then run broader checks when contracts,
  shared behavior, migrations, auth, or release-sensitive paths changed.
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

## Local Development

- Frontend with production API through SSH tunnel:

```bash
ssh -L 7000:localhost:7000 aq
```

- Backend local stack:

```bash
cd src/backend
docker compose up -d --build
```

## Deployment Notes

- `trunk` is the development branch.
- `frontend-production` and `backend-production` trigger deploys on push.
- Manual backend deploy, when explicitly requested, runs the bounded locked migrator first and replaces only the API workload. It does not pull or recreate mutable `pgbouncer:latest`:

```bash
ssh aq 'cd ~/adalqarau && exec 9>/run/lock/adalqarau-docker-maintenance.lock && flock -w 1800 9 && docker compose --project-directory ~/adalqarau -f docker-compose.yml --profile migrations pull migrator adalqarau && docker compose --project-directory ~/adalqarau -f docker-compose.yml --profile migrations run --rm --no-deps migrator && docker compose --project-directory ~/adalqarau -f docker-compose.yml up -d --no-deps --no-build adalqarau'
```
