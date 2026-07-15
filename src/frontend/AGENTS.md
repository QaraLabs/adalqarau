# Frontend Agent Instructions

Guidance for agents working in `src/frontend/`.

## Scope

This is the React frontend for AdalQarau. Treat `src/frontend/` as the only
frontend workspace. Do not hand-edit generated files in `proto/` or
`src/paraglide/`.

## Stack And Layout

- TanStack Start, TanStack Router, React 19, TypeScript.
- TanStack Query for server state.
- ConnectRPC clients generated from protobuf contracts.
- Tailwind CSS v4, shadcn/ui, Radix primitives, lucide-react icons.
- Paraglide/inlang for localization.
- Vitest for unit/browser tests, Playwright for e2e tests.

Important directories:

- `src/routes/` - TanStack file routes; authenticated pages live under `_auth`.
- `src/components/ui/` - shadcn/ui primitives.
- `src/components/indicators/`, `src/components/visualization/` - domain UI.
- `src/shared/api/` - Connect clients, API hooks, query keys.
- `messages/*.json` - localization source messages.

## Minimal Commands

From the repository root:

```bash
just frontend-type-check  # route/paraglide generation + TypeScript check
just frontend-lint        # oxlint/eslint
just frontend-build       # production build
just frontend-generate    # protobuf TS + Paraglide generation
```

From `src/frontend/` when working directly there:

```bash
pnpm dev
pnpm test
pnpm test:e2e
```

Node.js 25+ and pnpm 11+ are expected.

## API And State

- Prefer generated protobuf/Connect types over `any` or hand-written DTOs.
- Use `transport` for authenticated calls and `publicTransport` for public calls.
- Keep reusable domain API calls in `src/shared/api/*`.
- Use existing query key helpers from `src/shared/api/query-keys.ts`.
- Run `just frontend-generate` after protobuf changes that affect frontend types.
- Keep route visibility, sidebar navigation, command palette entries, titles, and
  role checks consistent.
- Use TanStack Query for server state; avoid duplicating remote data in component
  state unless it is needed for local UI interaction.

## UI And Code Style

- Reuse existing shadcn/ui components and domain components before creating new
  patterns.
- Use lucide-react icons for icon buttons and navigation.
- Use `cn` from `@/lib/utils` for conditional classes.
- Heavy analyst pages should be dense, scannable, table/filter oriented, and
  work-focused.
- Keep responsive behavior explicit with `min-w-0`, stable icon/button sizes,
  wrapping filter rows, and controlled overflow.
- User-facing strings should use Paraglide messages from
  `@/paraglide/messages.js` and source message JSON files.
- Avoid expanding older ad hoc locale maps when touching existing code.
- Keep TypeScript strict and avoid `any`.

## Verification

- Small UI or hook change: run `just frontend-type-check`.
- API wrapper, route, or shared component change: add `just frontend-lint`.
- Build/runtime-sensitive change: add `just frontend-build`.
- Component behavior with tests: run targeted `pnpm test`.
- Login, navigation, i18n, indicator statuses, or company search flows: use the
  local-only Playwright suite. Mutable E2E tests must use the SSH snapshot/restore
  helpers and clean newly-created MinIO objects in `finally` blocks.
