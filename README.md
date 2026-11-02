# AdalQarau

AdalQarau (Kazakh: **Адал Қарау**, “honest view”) is a source-available
platform for analyzing corruption risks in Kazakhstan public procurement.
It turns procurement data into explainable signals, evidence, reports, and
exports for analysts and administrators.

The hosted product is available at [adalqarau.kz](https://adalqarau.kz).
Procurement analytics require an authenticated account; the landing page is
public.

> [!IMPORTANT]
> A risk indicator is a decision-support signal for human review. It is not
> proof of corruption, collusion, or any other legal violation.

## What it does

- prioritizes suspicious contracts using explainable risk indicators;
- links each signal to supporting contracts, plans, payments, and metrics;
- analyzes repeated joint bidding and other supplier relationships;
- generates company reports and Excel exports asynchronously;
- restricts protected data by authenticated role and region;
- supports authenticated risk exploration, exports, and administration.

## Technology

| Area      | Stack                                                                 |
| --------- | --------------------------------------------------------------------- |
| Backend   | Go, Connect RPC/gRPC, PostgreSQL, sqlc, RustFS object storage         |
| Frontend  | React 19, TanStack Start/Router/Query/Form, Tailwind CSS 4, shadcn/ui |
| Contracts | Protocol Buffers, Buf                                                 |
| Tooling   | just, pnpm, Docker Compose                                             |

## Repository layout

```text
.
├── src/backend/       Go API, jobs, the analytics service, migrations, and
│                      local infrastructure
├── src/frontend/      React application
├── src/protobuf/      Shared API contracts
├── infra/             Self-hosting Compose and PostgreSQL configuration
├── .agents/skills/    Project skills for coding agents
└── justfile           Build, generation, and verification commands
```

See [`CONTEXT.md`](CONTEXT.md) for the domain language and invariants. More
focused documentation lives beside each part of the codebase:

- [`docs/README.md`](docs/README.md)
- [`src/backend/README.md`](src/backend/README.md)
- [`src/backend/internal/analytics/README.md`](src/backend/internal/analytics/README.md)
- [`src/frontend/AGENTS.md`](src/frontend/AGENTS.md)
- [`src/protobuf/AGENTS.md`](src/protobuf/AGENTS.md)
- [`infra/README.md`](infra/README.md)

## Getting started

Install the development tools listed below and Docker with Docker Compose for
the local backend stack.

```bash
git clone https://github.com/QaraLabs/adalqarau.git
cd adalqarau
just bootstrap
```

The toolchain requires Go 1.26, Node.js 26, pnpm 11, Buf, sqlc, protobuf
generators, the linters invoked by `just`, and `just` itself.

### Run the backend

Edit `src/backend/.env`, replacing every `replace-with-...` placeholder, then:

```bash
just backend-config-check
cd src/backend
docker compose --env-file .env up -d db pgbouncer rustfs clickhouse analytics
docker compose --env-file .env --profile migrations run --rm migrator
docker compose --env-file .env up -d --build adalqarau
```

The API listens on `http://localhost:7000` by default. Review the example
environment file before using non-development credentials.

### Run the frontend

In another shell:

```bash
just frontend-dev
```

The development URL is printed by Vite. Authentication uses Google OAuth; the
project does not implement its own username/password account system.

## Development commands

Run commands from the repository root:

| Command         | Purpose                                                  |
| --------------- | -------------------------------------------------------- |
| `just generate` | Generate backend, the analytics service, and frontend code and format it |
| `just format`   | Format handwritten backend, the analytics service, and frontend code     |
| `just lint`     | Run backend, the analytics service, SQL, protobuf, and frontend linters  |
| `just test`     | Run backend, the analytics service, and frontend tests                   |
| `just build`    | Build backend and analytics binaries and the frontend        |
| `just release`  | Run the complete local release preflight                 |
| `just --list`   | Show available commands                                  |

Useful scoped checks include `just backend-test`, `just backend-lint`,
`just frontend-test`, `just frontend-type-check`, `just frontend-lint`, and
`just frontend-build`.

Generated Go protobuf, Connect, and sqlc output under
`src/backend/internal/{pb,db}`, and generated frontend output under
`src/frontend/{proto,src/paraglide}` must be regenerated with `just`, not
edited by hand.

After changing a `.proto` file, run:

```bash
just generate
just backend-lint
just frontend-type-check
```

## Contributing

Bug reports, security reports, reproducible diagnostics, documentation feedback,
and design discussions are welcome. Start with [`CONTRIBUTING.md`](CONTRIBUTING.md)
before opening an issue or pull request. External code contributions are not
currently accepted until the joint licensors approve and publish a contributor
agreement.

Report vulnerabilities privately as described in [`SECURITY.md`](SECURITY.md).

Project policies and planning:

- [`ROADMAP.md`](docs/community/ROADMAP.md) — current direction, not a delivery
  promise;
- [`GOVERNANCE.md`](docs/community/GOVERNANCE.md) and
  [`MAINTAINERS.md`](docs/community/MAINTAINERS.md) — how decisions and repository
  ownership work;
- [`SUPPORT.md`](docs/community/SUPPORT.md) — where to ask questions;
- [`DATA_POLICY.md`](docs/community/DATA_POLICY.md) — responsibilities for source
  and exported data;
- [code of conduct](.github/CODE_OF_CONDUCT.md) — participation standards.

## License and commercial use

AdalQarau is **source-available**, not OSI-approved open-source software. The
source is distributed under the
[PolyForm Noncommercial License 1.0.0](LICENSE), which permits the
noncommercial uses described in that license.

Commercial use requires a separate written agreement. See
[`COMMERCIAL_LICENSE.md`](COMMERCIAL_LICENSE.md) and contact
[roman.vassilchenko.work@gmail.com](mailto:roman.vassilchenko.work@gmail.com).
Copyright and joint-licensor information is in [`NOTICE`](NOTICE).
Use of the project name and logo is addressed in
[`TRADEMARKS.md`](docs/community/TRADEMARKS.md).
