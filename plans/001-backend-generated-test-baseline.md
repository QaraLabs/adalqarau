# Plan 001: Make backend generated-code and excluded-package tests reproducible

> **Executor instructions**: Follow this plan step by step. Run every verification command before moving on. If a STOP condition occurs, stop and report.
>
> **Drift check (run first)**: `git diff --stat 7be872a5..HEAD -- justfile src/backend/.gitignore src/backend/internal/app src/backend/internal/repository src/backend/internal/pb src/backend/internal/db`
> If any in-scope file changed since this plan was written, compare the excerpts below with the live code before proceeding.

## Status

- **Priority**: P1
- **Effort**: M
- **Risk**: MED
- **Depends on**: none
- **Category**: dx
- **Planned at**: commit `7be872a5`, 2026-06-10

## Why this matters

`just backend-test` is the canonical backend verification command, but it excludes `internal/app` and `internal/repository`, even though those directories contain tests. A direct run of `go test -count=1 ./internal/app/... ./internal/repository/...` currently fails before tests execute because generated packages `internal/pb` and `internal/db` are absent in a fresh checkout. This makes handler/repository regressions easy to miss and leaves executors unclear whether they must run generation before tests.

## Current state

- `justfile:35-36` defines `TEST_EXCLUDE := "vendor.protogen|scripts|config|cmd|internal/pb|internal/app|internal/adapter|internal/middleware|internal/repository|mocks|tests"`.
- `justfile:126-137` builds the backend test package list from `go list ./...` after applying that exclusion, then runs `go test -count=1 -coverprofile=coverage/coverage.out -covermode=atomic $PKGS`.
- `src/backend/.gitignore:29-34` ignores generated files: `buf.gen.yaml`, `config/config.go`, `internal/db/`, `internal/pb/`, and service mocks.
- Recon showed `find src/backend/internal/app -name '*_test.go' | wc -l` returns `2` and `find src/backend/internal/repository -name '*_test.go' | wc -l` returns `6`.
- A direct excluded-package test run failed with missing generated package errors such as `no required module provides package github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1` and `.../internal/db`.

Repo convention: generated files must not be hand-edited. Use `just backend-generate` when proto, sqlc, config, RPC, or generated type state is missing or stale.

## Commands you will need

| Purpose | Command | Expected on success |
|---|---|---|
| Generate | `just backend-generate` | exit 0; `src/backend/internal/pb` and `src/backend/internal/db` exist |
| Narrow tests | `cd src/backend && go test -count=1 ./internal/app/... ./internal/repository/...` | exit 0 |
| Canonical backend tests | `just backend-test` | exit 0 and prints total coverage |
| Lint recipe | `just backend-lint` | exit 0 |

## Scope

**In scope**:
- `justfile`
- `src/backend/.gitignore` only if generated ignore policy needs a comment clarification
- Tests under `src/backend/internal/app` and `src/backend/internal/repository` only if they need small fixes to run after generation

**Out of scope**:
- Hand-editing `src/backend/internal/pb`, `src/backend/internal/db`, or service mocks
- Changing proto or SQL query behavior
- Adding new dependencies

## Git workflow

- Branch: `advisor/001-backend-generated-test-baseline`
- Commit message style: Conventional Commit, for example `test(backend): include app and repository packages in backend tests`
- Do not push or open a PR unless instructed.

## Steps

### Step 1: Establish generated-code baseline

Run `just backend-generate`. Do not edit generated files by hand. If required tools are missing, run `just backend-install-tools`, then retry generation.

**Verify**: `test -d src/backend/internal/pb -a -d src/backend/internal/db` -> exit 0.

### Step 2: Prove app and repository tests can run

Run `cd src/backend && go test -count=1 ./internal/app/... ./internal/repository/...`.

If tests fail from legitimate test assertions, fix only the tests or source needed to restore the existing intended behavior. If failures require a database or external service not available in ordinary CI, stop and report instead of weakening coverage.

**Verify**: command exits 0.

### Step 3: Include runnable app and repository packages in canonical backend tests

Update `TEST_EXCLUDE` in `justfile` so `internal/app` and `internal/repository` are not blanket-excluded. Keep generated, command, config, adapter, mocks, scripts, tests, and vendor exclusions unless a specific package proves safe and useful.

**Verify**: `just backend-test` -> exit 0 and includes app/repository package tests in the package list.

### Step 4: Keep lint aligned

Run `just backend-lint`. If lint now reports generated files, adjust the package filter or lint config without hand-editing generated files.

**Verify**: `just backend-lint` -> exit 0.

## Test plan

- No new behavior tests are required unless existing excluded tests fail after generation.
- If a test is fixed, model its style on nearby package tests such as `src/backend/internal/repository/anomalous_prices/get_anomalous_prices_test.go`.

## Done criteria

- [ ] `just backend-generate` exits 0.
- [ ] `cd src/backend && go test -count=1 ./internal/app/... ./internal/repository/...` exits 0.
- [ ] `just backend-test` exits 0 and no longer excludes all of `internal/app` and `internal/repository`.
- [ ] No generated files were hand-edited.
- [ ] `plans/README.md` status row updated.

## STOP conditions

- Generated packages cannot be produced with `just backend-generate`.
- App/repository tests require a live database or network service in ordinary runs.
- The needed fix requires changing API behavior, SQL schema, or protobuf contracts.

## Maintenance notes

After this lands, future handler and repository plans can use `just backend-test` as a real verification gate. Reviewers should check that the package filter is explicit enough to avoid accidentally running generated or external-integration packages.
