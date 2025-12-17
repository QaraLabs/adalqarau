# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

DACA Frontend - Vue.js 3 government procurement fraud detection dashboard for Kazakhstan. Uses TypeScript, Vite 7, and Feature Sliced Design (FSD) architecture.

## Commands

```bash
npm run dev          # Start dev server (runs stale-dep check first)
npm run build        # Type-check + build in parallel
npm run type-check   # Vue TSC type checking
npm run lint         # Run oxlint + eslint with auto-fix
npm run format       # Prettier format src/
npm run openapi      # Regenerate API types from OpenAPI spec
```

## Architecture

### Feature Sliced Design Layers

```
src/
├── app/          # App shell: layouts, router, App.vue
├── pages/        # Route target components
├── widgets/      # Composed UI (header, sidebar, footer)
├── features/     # User-facing features (theme-switcher, create-unload)
├── entities/     # Domain components (indicator, contract, unload)
└── shared/       # Infrastructure: api, stores, ui, lib, config
```

### Key Architectural Files

- `/src/shared/api/index.ts` - API client singleton with auth middleware
- `/src/shared/api/models.ts` - Domain types from OpenAPI schema
- `/src/shared/stores/user.ts` - User state (auth, tokens, profile)
- `/src/shared/stores/settings.ts` - App settings (theme)
- `/src/shared/lib/query-client.ts` - TanStack Query configuration
- `/src/shared/lib/bindings.ts` - Label/constant mappings (Russian localization)
- `/src/app/router/index.ts` - Vue Router with auth guards
- `/src/shared/router/pages.ts` - Route name enum

### API Layer

Uses `openapi-fetch` with generated TypeScript types from `/src/shared/api/schema.d.ts`. The API client (`api` singleton) automatically:
- Adds Bearer token from user store
- Handles 401 by triggering logout
- Throws `HTTPException` on errors

Regenerate types after API changes: `npm run openapi`

### State Management

- **Pinia stores** for client state (user auth, settings)
- **TanStack Vue Query** for server state with global error toasts
- **VueUse `useStorage`** for localStorage persistence
- **`useRouteQuery`** for URL-synced filters/pagination

### UI Components

Located in `/src/shared/ui/` - shadcn-vue style components built on Reka UI. Use `Page`, `PageHeader`, `PageContent`, `PageTitle` for page layouts.

### Entity Pattern

Each entity (`/src/entities/<name>/`) exports via barrel file:
- `ui/` - Reusable components
- `lib/` - Composables and utilities
- `index.ts` - Public API

### Routing

Auth-aware with `meta.auth`: `"required"` | `"forbidden"` | `"none"`. Route names defined in `RouteName` enum.

## Conventions

- Path alias: `@/` maps to `src/`
- Russian language for UI labels (see `bindings.ts`)
- Icons: Lucide Vue Next (primary), Radix Icons
- Storage keys prefixed via `getStorageKey()` utility
- Environment: `VITE_SERVER_URL` overrides API base (default: `https://api.daca.kz`)
