# CLAUDE.md | AGENTS.md

This file provides guidance to AI Agents when working with this repository.

## Project Overview

AdalQarau - **Адал Қарау** (каз. "честный взгляд") - система анализа государственных закупок Республики Казахстан с функциями выявления коррупционных рисков.

**Monorepo structure:**

- **adalqarau/** - Main monorepo
	- **src/backend/** - Go backend (Connect RPC / gRPC)
	- **src/protobuf/** - Shared protobuf contracts
	- **src/frontend/** - React/TanStack Start frontend
	- **justfile** - Unified build system for all projects

## MCP Servers

- `chrome-devtools` - UI testing and browser automation
- `claude_ai_Notion` - Notion integration for documentation

## Test Credentials

For testing the live system at <https://adalqarau.kz>, use credentials from `.env` file in the root directory:

- **Username:** `$DACA_USERNAME`
- **Password:** `$DACA_PASSWORD`

## Commands

All commands are run from the `adalqarau/` directory using `just`:

### Combined Commands

```bash
just generate    # Generate all code (backend proto + frontend types)
just build       # Build all (backend + frontend)
just test        # Test all
just lint        # Lint all
just format      # Format all
just release     # Full release: generate → format → lint → test
```

### Backend Commands

```bash
just backend-generate    # Regenerate protobuf + OpenAPI + config
just backend-build       # Build binaries
just backend-test        # Run tests with coverage
just backend-test-race   # Run tests with race detector
just backend-lint        # Run all linters
just backend-format      # Format code
```

### Frontend Commands

**Requires Node.js 25 and pnpm 11**

```bash
just frontend-install      # Install dependencies
just frontend-dev          # Start dev server
just frontend-build        # Build active React frontend
just frontend-lint         # Run frontend linting
just frontend-format       # Format frontend code
just frontend-generate     # Generate Connect client types from proto
just frontend-type-check   # Run frontend type checking
```

## Git Workflow

**IMPORTANT:** Never add `Co-Authored-By: Claude` or mention Claude in commits/PRs.

### Branch Strategy

- `trunk` - development branch (lint + test only, no deploy)
- `frontend-production` / `backend-production` - production branches (triggers deploy on push)
- Feature branches - no pipeline runs

### Feature Development

1. Create feature branch from `trunk`
2. Make changes
3. Run `just release` (runs full pipeline: generate → format → lint → test)
4. Create PR (feature → trunk) with description
5. Merge PR and delete feature branch
6. Wait for CI on `trunk` (~60s) - check status with `gh run list`
7. If pipeline fails: fix directly in `trunk` and push

### Release-please Commit Rules (IMPORTANT)

release-please only includes commits that follow Conventional Commits.

- Use format: `type(scope): message`
- For backend changes, use scope `backend` (example: `fix(backend): ...`)
- For frontend changes, use scope `frontend` (example: `feat(frontend): ...`)
- Supported useful types: `feat`, `fix`, `perf`, `refactor`, `build`, `chore`, `ci`, `docs`, `test`, `style`
- Avoid plain messages like `update stuff` or `some fixes` - they are ignored by release-please parser
- If release-please reports `commit could not be parsed`, create a follow-up conventional commit for the affected path

### Deployment

1. Create PR from `trunk` to `frontend-production` or `backend-production`
2. Merge PR → triggers deploy workflow
3. After deploy: wait 30s, merge release-please PR on `trunk`

**Manual deploy (no GitHub pipeline):** stop containers first, then rebuild:

```bash
ssh aq "cd ~/adalqarau/prod/src/backend && git fetch origin && git reset --hard origin/trunk && docker compose stop api hatchet-worker telegram-bot && docker compose up -d --build api hatchet-worker telegram-bot"
```

## Local Development

**Frontend with prod API (via SSH tunnel):**

```bash
ssh -L 7000:localhost:7000 aq
```

Then select `local` in DevTools.

**Primary frontend local development:**

```bash
cd src/frontend
pnpm install
pnpm dev
```

**Backend local development:**

```bash
cd src/backend
docker compose up -d --build
```

**After proto changes:**

1. Run `just generate` in adalqarau/ (generates both backend proto and frontend types)

## Server Access

SSH: `ssh aq` (requires VPN)

```bash
# Database
ssh aq "docker exec -it daca-prod-db psql -U daca-admin -d daca"

# Logs
ssh aq "docker logs -f daca-prod-api"

# Restart
ssh aq "cd ~/adalqarau/prod/src/backend && docker compose restart api"
```

## Important Notes

### Database Migrations

For `CREATE INDEX CONCURRENTLY`:

```sql
-- +goose Up
-- +goose NO TRANSACTION
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_example ON table(column);
```

### Logger Usage

```go
import "github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

logger.Info(ctx, "Processing", "key", value)
logger.Error(ctx, "Failed", logger.WithError(err))
```

### After Generating Code

Always run `just generate` after:

- Adding/modifying `.proto` files
- Changing config schema
- Adding new RPC methods

This ensures both backend and frontend types are in sync.

### Code Style

- Backend: Follow Go conventions, use `gofmt`, `goimports`, `golines`
- Frontend: Use `src/frontend/`; prefer generated Connect/protobuf types
- Always run `just format` before committing
- **Never write comments** unless the logic is genuinely non-obvious. Do not add godoc comments, inline explanations, or section headers to code you write or modify. The code should speak for itself.
