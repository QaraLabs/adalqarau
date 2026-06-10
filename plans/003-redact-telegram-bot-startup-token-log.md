# Plan 003: Remove Telegram bot token material from startup logs

> **Executor instructions**: Follow this plan step by step. Run every verification command before moving on. If a STOP condition occurs, stop and report.
>
> **Drift check (run first)**: `git diff --stat 7be872a5..HEAD -- src/backend/cmd/telegram_bot src/backend/internal/tools/logger`

## Status

- **Priority**: P1
- **Effort**: S
- **Risk**: LOW
- **Depends on**: none
- **Category**: security
- **Planned at**: commit `7be872a5`, 2026-06-10

## Why this matters

The Telegram bot logs the first characters of its token at startup. Even partial token material in logs is unnecessary, can aid secret correlation, and violates the repository rule to never log credentials, tokens, passwords, raw auth headers, or sensitive personal data. The service only needs to log that startup began, not any token-derived value.

## Current state

- `src/backend/AGENTS.md:79-80` says not to log credentials, tokens, passwords, raw auth headers, or sensitive personal data.
- `src/backend/cmd/telegram_bot/main.go:112-115` initializes the bot service, then logs `logger.Info(ctx, "Starting Telegram bot", "token", cfg.Telegram.Token[:10]+"...")`.
- `src/backend/internal/tools/logger/logger.go:150-178` has `WithError` and PII scrubbing helpers, but structured fields with a `token` key should not be emitted at all when avoidable.

## Commands you will need

| Purpose | Command | Expected on success |
|---|---|---|
| Narrow test/build | `cd src/backend && go test -count=1 ./cmd/telegram_bot` | exit 0 or `[no test files]` |
| Backend build | `just backend-build` | exit 0 |
| Backend lint | `just backend-lint` | exit 0 |

## Scope

**In scope**:
- `src/backend/cmd/telegram_bot/main.go`
- Optional narrow test under `src/backend/cmd/telegram_bot` if a helper is introduced

**Out of scope**:
- Changing Telegram bot polling behavior
- Changing logger redaction policy globally
- Logging any token prefix, hash, length, or derived token fingerprint

## Git workflow

- Branch: `advisor/003-redact-telegram-bot-startup-token-log`
- Commit message style: `fix(backend): avoid logging telegram bot token material`
- Do not push or open a PR unless instructed.

## Steps

### Step 1: Remove token material from the startup log

Change the startup log to omit the token field entirely. If useful, include non-sensitive fields such as chat/topic configuration counts, but prefer the smallest change:

```go
logger.Info(ctx, "Starting Telegram bot")
```

**Verify**: `rg -n '"token"|Token\\[:|TELEGRAM_BOT_TOKEN|cfg\\.Telegram\\.Token\\[:' src/backend/cmd/telegram_bot src/backend/internal/service/telegram_bot` -> no startup log emits token material.

### Step 2: Run narrow verification

Run the package test command for the bot.

**Verify**: `cd src/backend && go test -count=1 ./cmd/telegram_bot` -> exit 0 or `[no test files]`.

### Step 3: Run release-sensitive checks

Because this touches an executable entrypoint, run build and lint.

**Verify**: `just backend-build` and `just backend-lint` -> both exit 0.

## Test plan

- No new unit test is required for a one-line log removal unless a helper is introduced.
- The `rg` command above is the regression guard.

## Done criteria

- [ ] No Telegram bot startup log includes token material.
- [ ] `cd src/backend && go test -count=1 ./cmd/telegram_bot` exits 0 or reports no test files.
- [ ] `just backend-build` and `just backend-lint` exit 0.
- [ ] `plans/README.md` status row updated.

## STOP conditions

- The bot depends on the token prefix log for an operational health check.
- The fix appears to require changing config loading or Telegram adapter construction.

## Maintenance notes

Reviewer focus should be narrow: no token field, no replacement fingerprint, no behavior change. Future startup diagnostics should log configuration presence or component names, not secret-derived values.
