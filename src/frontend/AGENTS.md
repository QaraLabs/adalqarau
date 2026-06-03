# CLAUDE.md | AGENTS.md

This file provides guidance to AI agents working in `src/frontend/`.

## Purpose

`frontend` is the React/TanStack Start frontend for DACA (`Адал Қарау`), the Kazakhstan public procurement analysis system focused on corruption-risk detection, analyst workflows, company investigation, exports, and admin tooling.

## Priority

- Treat `src/frontend/` as the only frontend workspace.
- New features and bug fixes should be implemented here unless the user explicitly asks for something else.

## Tech stack

- TanStack Start + React 19 + TypeScript
- TanStack Router + TanStack Query
- ConnectRPC generated clients
- Tailwind CSS + shadcn/ui
- Vite

## Commands

Run commands from `src/frontend/`.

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
- Use Paraglide messages for all user-facing localized copy. Do not branch on locale in components to return translated strings or maintain ad-hoc locale maps.
- Prefer composable React APIs for app-owned presentational components. Do not pass visible regions such as titles, descriptions, actions, facts, or arbitrary JSX through props when children or compound composition is clearer.
- Keep route visibility, auth guards, and role checks consistent across sidebar, command palette, and route components.
- Document backend/proto limitations directly in task notes or repository docs when they affect frontend behavior.

## Focus

- API contract correctness
- removal of unsafe `any` usage
- navigation/auth consistency
- UX polish on heavy analyst pages such as visualization, suspicious contracts, company search, unloads, and admin
