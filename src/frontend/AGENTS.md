# CLAUDE.md | AGENTS.md

This file provides guidance to AI agents working in `src/frontend/`.

## Purpose

`frontend` is the legacy Vue frontend for DACA (`Адал Қарау`), the Kazakhstan public procurement analysis system focused on corruption-risk detection, analyst workflows, company investigation, exports, and admin tooling.

This workspace remains the production reference for behavior, copy, and mature feature coverage.

## Priority relationship with `frontend-start`

- `src/frontend-start/` has higher strategic priority.
- New features added in `src/frontend/` should also be implemented in `src/frontend-start/`, with `frontend-start` treated as the more important target.
- If the user asks for frontend work without specifying a workspace, prefer `frontend-start` unless the task is clearly tied to Vue-only code or current production behavior.
- When fixing a bug here, check whether the same issue exists in `frontend-start`.

## Role of this workspace

- Use `src/frontend/` as the reference implementation for feature parity and established product behavior.
- Preserve production behavior unless the user explicitly requests a behavior change.
- Avoid introducing net-new product divergence from `frontend-start` unless there is a strong reason.

## Tech stack

- Vue 3 + TypeScript
- Vite
- Tailwind CSS v4
- Pinia
- TanStack Vue Query
- OpenAPI-generated client types

## Commands

Run commands from `src/frontend/`.

```bash
pnpm dev
pnpm build
pnpm lint
pnpm format
pnpm type-check
```

## Working rules

- Keep `frontend` usable as the parity reference for `frontend-start`.
- If implementing a new feature here, mirror it in `frontend-start` unless explicitly out of scope.
- When backend responses or UX details are ambiguous, this workspace is the first place to inspect for intended behavior.
- Document major parity gaps in `src/frontend-start/PLAN.md`.
