# Plan 004: Check pgx rows iteration errors consistently

> **Executor instructions**: Follow this plan step by step. Run every verification command before moving on. If a STOP condition occurs, stop and report.
>
> **Drift check (run first)**: `git diff --stat 7be872a5..HEAD -- src/backend/internal/repository src/backend/internal/service src/backend/internal/tools`

## Status

- **Priority**: P2
- **Effort**: M
- **Risk**: LOW
- **Depends on**: plans/001-backend-generated-test-baseline.md
- **Category**: bug
- **Planned at**: commit `7be872a5`, 2026-06-10

## Why this matters

Manual `pgx.Rows` loops must check `rows.Err()` after iteration. Without that check, a query error that occurs after some rows are read can be silently ignored and callers may receive incomplete analytics data as if it were complete. Several repository files already follow the correct pattern, but a subset still returns immediately after the loop.

## Current state

- `src/backend/internal/repository/anomalous_prices/get_anomalous_prices.go:249-272` queries rows, scans in a loop, and returns `results, nil` without checking `rows.Err()`.
- `src/backend/internal/repository/home/repository.go:276-298` scans indicator status counts and returns `result, nil` without checking `rows.Err()`.
- `src/backend/internal/repository/admin/company_reports.go:79-108` is the local exemplar: it defers `rows.Close()`, scans rows, then returns `fmt.Errorf("%s: iterate rows: %w", op, rowsErr)` if `rows.Err()` is non-nil.
- `src/backend/internal/repository/joint_bidders/get_frequent_cobidders.go:643-645` is another exemplar using `fmt.Errorf("%s: error iterating rows: %w", op, rowsErr)`.

Recon commands found many `defer rows.Close()` sites and many existing `rows.Err()` checks, so this plan is a targeted consistency sweep rather than a new abstraction.

## Commands you will need

| Purpose | Command | Expected on success |
|---|---|---|
| Find rows loops | `rg -n "defer rows\\.Close\\(\\)" src/backend/internal/repository src/backend/internal/service src/backend/internal/tools --glob '*.go' --glob '!*_test.go'` | lists all manual rows loops |
| Find rows.Err checks | `rg -n "rows\\.Err\\(\\)" src/backend/internal/repository src/backend/internal/service src/backend/internal/tools --glob '*.go' --glob '!*_test.go'` | each manual loop has a corresponding check or delegates to scanner that checks |
| Narrow tests | `cd src/backend && go test -count=1 ./internal/repository/...` | exit 0 after Plan 001 |
| Backend tests | `just backend-test` | exit 0 |
| Lint | `just backend-lint` | exit 0 |

## Scope

**In scope**:
- Manual rows loops under `src/backend/internal/repository`
- Manual rows loops under `src/backend/internal/service` or `src/backend/internal/tools` if any are found
- Existing package tests only if needed to assert a helper behavior

**Out of scope**:
- Refactoring SQL queries
- Changing result shapes, pagination, filters, or sorting
- Replacing all scanner loops with a new generic abstraction
- Touching generated `internal/db`

## Git workflow

- Branch: `advisor/004-check-pgx-rows-iteration-errors`
- Commit message style: `fix(backend): check pgx row iteration errors`
- Do not push or open a PR unless instructed.

## Steps

### Step 1: Inventory unchecked loops

Run both `rg` commands from the command table. For every `defer rows.Close()` site, confirm whether the function itself checks `rows.Err()` after the loop or delegates to a scanner helper that checks it.

**Verify**: produce a short local checklist of unchecked sites before editing.

### Step 2: Add rows.Err checks to unchecked functions

For each unchecked loop, add the same pattern used in `admin.Repository.GetCompanyReports`: after the `for rows.Next()` loop and before returning successful data, check `rows.Err()` and wrap the error with the function operation.

Example target shape:

```go
if rowsErr := rows.Err(); rowsErr != nil {
	return nil, fmt.Errorf("%s: iterate rows: %w", op, rowsErr)
}
```

Adjust return values to match each function signature.

**Verify**: `gofmt -w <changed go files>` -> exit 0.

### Step 3: Add narrow tests where practical

If a package already has a lightweight repository unit test around SQL-building or scanner helpers, add a test for any newly touched scanner helper. Do not introduce a real database dependency just to test `rows.Err()`.

**Verify**: `cd src/backend && go test -count=1 ./internal/repository/anomalous_prices ./internal/repository/home ./internal/repository/joint_bidders` -> exit 0 after Plan 001.

### Step 4: Run broad checks

Run backend tests and lint.

**Verify**: `just backend-test` and `just backend-lint` -> both exit 0.

## Test plan

- Prefer existing package tests when scanner helpers can be tested without a database.
- If no practical no-database test seam exists, rely on `go test` plus lint and include the unchecked-site checklist in the PR description.

## Done criteria

- [ ] Every manual `pgx.Rows` loop under the in-scope directories checks `rows.Err()` or delegates to a helper that checks it.
- [ ] No behavior changes beyond returning iteration errors instead of partial successful data.
- [ ] Narrow repository tests exit 0 after Plan 001.
- [ ] `just backend-test` and `just backend-lint` exit 0.
- [ ] `plans/README.md` status row updated.

## STOP conditions

- A rows loop intentionally ignores iteration errors and has a documented reason.
- The sweep requires changing SQL semantics or adding database-backed tests.
- Plan 001 has not established a generated-code/test baseline.

## Maintenance notes

Future repository code should use the same post-loop check. Reviewers should look for successful returns immediately after `for rows.Next()` as a sign this bug can reappear.
