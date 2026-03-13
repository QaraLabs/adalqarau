# CLAUDE.md | AGENTS.md

This file provides guidance to AI Agents when working with this repository.

## Project Overview

DACA - **Адал Қарау** (каз. "честный взгляд") - система анализа государственных закупок Республики Казахстан с функциями выявления коррупционных рисков.

**Monorepo structure:**

- **daca/** - Main monorepo
  - **src/backend/** - Go backend (Connect RPC + REST gateway)
  - **src/frontend/** - Vue 3 frontend (TypeScript + Vite + Tailwind v4)
  - **justfile** - Unified build system for all projects

## MCP Servers

- `chrome-devtools` - UI testing and browser automation
- `claude_ai_Notion` - Notion integration for documentation

## Test Credentials

For testing the live system at <https://adalqarau.kz>, use credentials from `.env` file in the root directory:

- **Username:** `$DACA_USERNAME`
- **Password:** `$DACA_PASSWORD`

## Commands

All commands are run from the `daca/` directory using `just`:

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

**Requires Node.js 24**

```bash
just frontend-install      # Install dependencies
just frontend-dev          # Start dev server
just frontend-build        # Build with type checking
just frontend-lint         # Run oxlint + eslint (with --fix)
just frontend-format       # Format with prettier
just frontend-openapi      # Generate types from local proto (ALWAYS use this)
just frontend-type-check   # Run TypeScript type checking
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

### Backend OpenAPI Version Tagging

- `just backend-generate` writes OpenAPI version into `src/protobuf/buf.gen.yaml` and `src/backend/api/swagger/openapi.yaml`
- The version must come from backend tags (`backend-v*`), not frontend tags
- Do not edit these generated version values manually; regenerate with `just backend-generate`

### Deployment

1. Create PR from `trunk` to `frontend-production` or `backend-production`
2. Merge PR → triggers deploy workflow
3. After deploy: wait 30s, merge release-please PR on `trunk`

**Manual deploy (no GitHub pipeline):** stop containers first, then rebuild:

```bash
ssh aq "cd ~/daca-api/prod/src/backend && git fetch origin && git reset --hard origin/trunk && docker compose stop api jobs sync-contracts telegram-bot swagger && docker compose up -d --build api jobs sync-contracts telegram-bot swagger"
```

## Local Development

**Frontend with prod API (via SSH tunnel):**

```bash
ssh -L 7000:localhost:7000 aq
```

Then select `local` in DevTools.

**Backend local development:**

```bash
cd src/backend
docker compose up -d --build
```

**After proto changes:**

1. Run `just generate` in daca/ (generates both backend proto and frontend types)

## Server Access

SSH: `ssh aq` (requires VPN)

```bash
# Database
ssh aq "docker exec -it daca-prod-db psql -U daca-admin -d daca"

# Logs
ssh aq "docker logs -f daca-prod-api"

# Restart
ssh aq "cd ~/daca-api/prod/src/backend && docker compose restart api"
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
import "github.com/DACA-Project/daca/src/backend/internal/tools/logger"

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
- Frontend: Follow Prettier/ESLint config, use feature-sliced design
- Always run `just format` before committing
