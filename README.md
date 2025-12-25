# DACA Frontend

Government procurement fraud detection dashboard for Kazakhstan. Built with Vue.js 3, TypeScript, and Feature Sliced Design architecture.

## Live Environments

| Environment | URL | Deployment |
|-------------|-----|------------|
| **Production** | [daca.kz](https://daca.kz) | Cloudflare Pages (main branch) |
| **Stage** | [stage-fe.daca.kz](https://stage-fe.daca.kz) | Cloudflare Pages (test branch) |

### Related Services

| Service | Production | Test |
|---------|------------|------|
| API | [api.daca.kz](https://api.daca.kz) | [api-test.daca.kz](https://api-test.daca.kz) |
| Swagger | [swagger.daca.kz](https://swagger.daca.kz) | [swagger-test.daca.kz](https://swagger-test.daca.kz) |

## Features

### Fraud Detection Indicators

| Indicator | Description |
|-----------|-------------|
| Contract Diff | Contracts with significant amount increases |
| Customer-Supplier Pairs | High-intensity partnership analysis |
| Problematic Contracts | Accelerated payment approval detection |
| Dumping Contracts | Anti-dumping violation detection |
| Minimal Dumping | Fast dumping contract detection |
| Frequent Cobidders | Joint tender participation patterns |
| Company Indicators | Aggregated fraud signals per company |

### Core Functionality

- **Dashboard** - Overview of indicators, tasks, team activity, and recent decisions
- **Indicator Tables** - Filterable, sortable tables with URL-synced state
- **Company Search** - Search and analyze companies by BIN
- **Data Export** - Excel export with Telegram notifications
- **Admin Panel** - User, role, and region management
- **Account Settings** - Profile management with Telegram integration

## Technology Stack

| Component | Technology |
|-----------|------------|
| Framework | Vue.js 3.5 |
| Language | TypeScript 5.9 (strict) |
| Build | Vite 7.1 |
| Architecture | Feature Sliced Design |
| State (Client) | Pinia 3.0 |
| State (Server) | TanStack Vue Query 5.x |
| UI Framework | Reka UI (headless) |
| Styling | Tailwind CSS 4.1 |
| Forms | VeeValidate + Zod |
| Icons | Lucide Vue Next |
| API | openapi-fetch (typed) |

## Quick Start

### Prerequisites

- Node.js 24+ (see `.nvmrc`)
- pnpm 10+

### Setup

```bash
git clone https://github.com/DACA-Project/daca-fe
cd daca-fe

pnpm install
pnpm run dev
```

### Commands

| Command | Description |
|---------|-------------|
| `pnpm run dev` | Start dev server |
| `pnpm run build` | Type-check + production build |
| `pnpm run type-check` | Vue TSC type checking |
| `pnpm run lint` | Run oxlint + eslint with auto-fix |
| `pnpm run format` | Prettier format |
| `pnpm run openapi` | Regenerate API types from OpenAPI spec |

## Architecture

### Feature Sliced Design

Layers with strict import hierarchy (imports only flow downward):

```
src/
├── app/              # App shell: layouts, router, App.vue
├── pages/            # Route components (9 pages)
├── widgets/          # Composed UI: header, sidebar, footer
├── features/         # User features: create-unload, theme-switcher
├── entities/         # Domain: indicator, contract, unload
└── shared/           # Infrastructure layer
    ├── api/          # API client + OpenAPI types
    ├── stores/       # Pinia stores (user, settings)
    ├── ui/           # Base components (shadcn-vue style)
    ├── lib/          # Utilities, formatters, bindings
    ├── router/       # Route definitions
    └── config/       # Environment configuration
```

### Pages

| Route | Page | Auth |
|-------|------|------|
| `/` | Dashboard | Required |
| `/login` | Authentication | Forbidden |
| `/indicators/:indicator` | Indicator Tables | Required |
| `/unloads` | Export Management | Required |
| `/account` | User Settings | Required |
| `/admin` | Admin Panel | Required |
| `/maintenance` | System Maintenance | None |
| `/404` | Not Found | None |

### Key Patterns

**API Client** (`@/shared/api`)
- Singleton with auth middleware
- Auto-adds Bearer token
- Handles 401 with logout redirect
- Regenerate types: `pnpm run openapi`

**State Management**
- Pinia for client state (auth, theme)
- TanStack Query for server state (caching, refetching)
- `useRouteQuery` for URL-synced filters

**UI Components** (`@/shared/ui`)
- shadcn-vue style on Reka UI
- Page layout: `Page`, `PageHeader`, `PageContent`, `PageTitle`
- Data display: `DataTable`, `TablePagination`, `Badge`

**Entity Pattern** (`@/entities/<name>`)
```
entities/
├── indicator/
│   ├── ui/           # Vue components
│   ├── lib/          # Composables (useTable)
│   └── index.ts      # Public API
```

## Environment

### Configuration

```bash
# Optional: Override API URL (defaults to api.daca.kz / api-test.daca.kz)
VITE_SERVER_URL=https://api.daca.kz
```

Environment is auto-detected and can be switched in-app (stored in localStorage).

### Build Info

Version format: `{package.json.version}.{commit_sha}` (e.g., `3.10.0.abc123de`)

## Development

### Localization

All UI strings are in Russian. Labels and constants are defined in `@/shared/lib/bindings.ts`:

```typescript
import { INDICATOR_LABEL, UNLOAD_STATUS_LABEL } from "@/shared/lib/bindings";
```

### Path Alias

`@/` maps to `src/`

### Forms

```typescript
import { useForm } from "vee-validate";
import { toTypedSchema } from "@vee-validate/zod";
import * as z from "zod";

const schema = toTypedSchema(z.object({
  reason: z.string().min(2, "Пожалуйста, введите причину"),
}));

const form = useForm({ validationSchema: schema });
```

### TanStack Query

```typescript
const { data } = useQuery({
  queryKey: computed(() => ["private", "items", page.value]),
  queryFn: () => api.getItems({ page: page.value }),
  placeholderData: keepPreviousData,
});
```

## CI/CD

### GitHub Actions

| Workflow | Trigger | Description |
|----------|---------|-------------|
| `ci.yml` | PR | Type-check, lint, format check |
| `release-please.yml` | Push to main | Automated versioning and releases |

### Deployment

Cloudflare Pages automatically deploys:
- `main` branch → Production
- `test` branch → Stage (stage-fe.daca.kz)

### Git Workflow

Default branch is `test`. Work directly on `test` or create feature branches.

```bash
# Option 1: Direct work on test
git checkout test && git pull
# Make changes
git commit -am "feat: description"
git push origin test
# Auto-deploys to stage-fe.daca.kz

# Option 2: Feature branches
git checkout test && git pull
git checkout -b feature/description
# Make changes
git push origin feature/description
gh pr create --base test

# Production deployment
gh pr create --base main --head test
# After merge, auto-deploys to production
```

## External Links

| Resource | URL |
|----------|-----|
| Telegram Bot | [t.me/daca_info_bot](https://t.me/daca_info_bot) |
| News Channel | [t.me/daca_news](https://t.me/daca_news) |
| Support Chat | [t.me/daca_news_chat](https://t.me/daca_news_chat) |

---

_Last Updated: December 25, 2025_ | _Vue 3.5_ | _TypeScript 5.9_ | _Vite 7.1_
