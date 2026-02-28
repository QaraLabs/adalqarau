# CLAUDE.md | AGENTS.md

This file provides guidance to AI agents working in `src/frontend-start/`.

## Purpose

`frontend-start` is the new React/TanStack Start frontend for DACA (`Адал Қарау`), the Kazakhstan public procurement analysis system focused on corruption-risk detection, analyst workflows, company investigation, exports, and admin tooling.

This workspace is the forward-looking frontend. It is intended to replace the legacy Vue frontend once feature parity and stability are good enough.

## Priority

- Treat `src/frontend-start/` as the primary frontend for new work.
- New features should be implemented here first unless the user explicitly asks otherwise.
- When a feature already exists in `src/frontend/`, use it as the reference implementation for behavior and product expectations.
- When fixing bugs or adding features in `src/frontend/`, check whether the same work is needed in `src/frontend-start/` and prioritize keeping `frontend-start` equal or better.

## Current role of the legacy frontend

- `src/frontend/` is the production reference and the best source of truth for existing behavior.
- `src/frontend-start/` is the migration target and should steadily absorb that feature set.
- If the two frontends differ, do not assume the React implementation is correct. Verify against the Vue frontend, generated API types, and current product behavior.

## Tech stack

- TanStack Start + React 19 + TypeScript
- TanStack Router + TanStack Query
- ConnectRPC generated clients
- Tailwind CSS + shadcn/ui
- Vite

## Commands

Run commands from `src/frontend-start/`.

```bash
pnpm dev
pnpm build
pnpm lint
pnpm format
pnpm type-check
pnpm test
```

## Working rules

- Prefer generated protobuf/Connect types over `any` and ad-hoc response shapes.
- Keep route visibility, auth guards, and role checks consistent across sidebar, command palette, and route components.
- For parity work, compare against `src/frontend/` before changing user-facing behavior.
- Update `PLAN.md` when parity status changes materially.
- If a backend/proto limitation blocks parity, document it explicitly in `PLAN.md` instead of silently diverging.

## Migration focus

The remaining work is not just route parity. Focus on:

- behavior parity with the Vue frontend
- API contract correctness
- removal of unsafe `any` usage
- navigation/auth consistency
- UX polish on heavy analyst pages such as visualization, suspicious contracts, company search, unloads, and admin
