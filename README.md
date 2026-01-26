# DACA Frontend

Stage: https://stage-fe.daca.kz

This is the frontend for DACA, built with Vue 3 and Vite. It uses a feature-sliced
structure (app/pages/widgets/features/entities/shared), Tailwind CSS v4, Pinia for
state, and TanStack Vue Query for server data.

## Quick start

Prereqs:
- Node.js 24 (see `.nvmrc`)
- pnpm (recommended)

Install and run:
```bash
pnpm install
pnpm dev
```

Build/preview:
```bash
pnpm build
pnpm preview
```

## Environment and configuration

- `VITE_SERVER_URL` (optional): Overrides API base URL.
  - Default: `https://api.daca.kz/`
  - Set in `.env` or your shell environment.
- In non-production builds, a DevTools popover appears (top-right) allowing:
  - Theme switch (auto/light/dark)
  - API host switch (local/test/production or custom `VITE_SERVER_URL`)

Configuration sources:
- `env.ts` defines the typed env schema.
- `src/shared/config/index.ts` chooses API base URL and external links.

## Project structure

The codebase uses a feature-sliced layout:

- `src/app` - App shell and top-level composition.
  - `App.vue` wires auth redirects, global UI (toasts/devtools), and router view.
  - `router/index.ts` defines routes and auth guards.
  - `layouts/` contains layout shells (dashboard).
- `src/pages` - Route-level pages (Home, Indicators, Unloads, etc).
- `src/widgets` - Page sections/layout widgets (header, sidebar, footer).
- `src/features` - User flows and interactive features (login, filters, tools).
- `src/entities` - Domain-level UI pieces (indicator, contract, unload).
- `src/shared` - Reusable UI, utilities, assets, and infra:
  - `api/` - OpenAPI client, models, and schema.
  - `ui/` - Shared UI components (shadcn-vue/reka-ui based).
  - `lib/` - Utilities (formatters, dates, bindings, query client, posthog).
  - `stores/` - Pinia stores (`user`, `settings`).
  - `assets/` - Base Tailwind theme and global styles.

## Routing and navigation

Routes live in `src/app/router/index.ts`.

Key routes:
- `/` -> Home
- `/indicators/:indicator` -> Indicator detail
- `/unloads` -> Unloads
- `/visualization` -> Visualization dashboard
- `/account`, `/admin`, `/faq`
- `/login` (auth forbidden)
- `/maintenance` (auth none)
- `/:pathMatch(.*)*` -> 404

Route guards:
- `meta.auth === "required"` redirects to login if not authorized.
- `meta.auth === "forbidden"` redirects to home if already authorized.
- Login redirects can include `?next=/path`, and are validated for safety.

## State and data

State:
- Pinia stores in `src/shared/stores`.
  - `user` handles tokens, profile validation, and logout.
  - `settings` handles theme mode and system theme sync.

Server data:
- TanStack Vue Query is configured in `src/shared/lib/query-client.ts`.
  - Global error handling shows toast notifications.
  - Default stale/gc times and retry rules are centralized there.

## API client and types

The API client is in `src/shared/api/index.ts` and wraps `openapi-fetch`.
It:
- Adds `Authorization` header if authenticated.
- Normalizes errors into `HTTPException`.
- Logs out on 401 responses.

OpenAPI types:
- Generated to `src/shared/api/schema.d.ts`.
- Update by running one of:
  - `pnpm openapi`
  - `pnpm openapi-test`
  - `pnpm openapi-local`

## Authentication flow

- Tokens and user data are stored in localStorage via Pinia.
- On app load, user validation runs through `auth/validate`.
  - Validation is skipped if the JWT TTL is still fresh.
- If a protected route is visited unauthenticated, the user is redirected to
  `/login?next=...`.
- If a logged-in user visits `/login`, they are redirected to `/`.

## UI system and styling

- Tailwind CSS v4 + `tw-animate-css` for transitions.
- `src/shared/assets/base.css` defines design tokens and base theme.
- UI components are in `src/shared/ui`, aligned with shadcn-vue and reka-ui.
- Page transitions are defined in `base.css` and used in `DashboardLayout.vue`.

## Analytics

PostHog is initialized in `src/shared/lib/posthog`.
- Captures page views on route change.
- Disabled in non-production builds.

## Tooling

Scripts in `package.json`:
- `pnpm dev` - Run dev server.
- `pnpm build` - Type-check + build.
- `pnpm preview` - Preview production build.
- `pnpm lint` - Run oxlint + eslint (auto-fix).
- `pnpm format` - Prettier format `src/`.
- `pnpm openapi` - Regenerate OpenAPI types.

ESLint config: `eslint.config.ts`  
Prettier config: `.prettierrc.js`

## Working in the codebase

Adding a new page:
1. Create a page component under `src/pages/<name>/Page.vue`.
2. Register the route in `src/app/router/index.ts`.
3. Add navigation to the sidebar if needed (`src/widgets/app-sidebar`).

Adding a new feature:
1. Create a feature folder under `src/features/<feature>/`.
2. Keep API/data access in shared `api` and UI in `shared/ui` when reusable.
3. Expose the feature via `index.ts` for clean imports.

Adding a new API endpoint:
1. Update OpenAPI schema and regenerate types.
2. Add a typed wrapper in `src/shared/api/index.ts`.
3. Use it in pages/features via Vue Query.

## Build metadata

The build injects `__BUILD_INFO__` using `vite.config.ts`:
- `version`: `package.json` version + short commit SHA (if available).

## Common pitfalls

- API base URL: if the app is calling the wrong API, verify `.env` and
  DevTools API selection in non-prod.
- Schema drift: if TypeScript types are missing for new endpoints, regenerate
  OpenAPI types.
- Login loops: ensure route `meta.auth` is set correctly for new pages.
