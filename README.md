# AdalQarau

AdalQarau (Kazakh: **Адал Қарау**, “honest view”) is a source-available
platform for analyzing corruption risks in Kazakhstan public procurement.
It turns procurement data into explainable signals, evidence, reports, and
exports for analysts and administrators.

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

| Area | Stack |
| --- | --- |
| Backend | Go, Connect RPC/gRPC, PostgreSQL, ClickHouse, sqlc, RustFS object storage |
| Frontend | React 19, TanStack Start/Router/Query/Form, Tailwind CSS 4, shadcn/ui |
| Contracts | Protocol Buffers, Buf |
| Tooling | Nix flakes, just, pnpm, Docker Compose |

## Repository layout

```text
.
├── src/backend/       Go services, jobs, migrations, and local infrastructure
├── src/frontend/      React application
├── src/protobuf/      Shared API contracts
├── infra/             Self-hosting Compose and PostgreSQL configuration
├── .agents/skills/    Project skills for coding agents
├── flake.nix          Reproducible development toolchain
└── justfile           Build, generation, and verification commands
```

See [`CONTEXT.md`](CONTEXT.md) for the domain language and invariants. More
focused documentation lives beside each part of the codebase:

- [`src/backend/README.md`](src/backend/README.md)
- [`src/frontend/AGENTS.md`](src/frontend/AGENTS.md)
- [`src/protobuf/AGENTS.md`](src/protobuf/AGENTS.md)
- [`infra/README.md`](infra/README.md)

## Getting started

The recommended development environment is the pinned Nix shell. Docker with
Docker Compose is also required for the local backend stack.

```bash
git clone https://github.com/QaraLabs/adalqarau.git
cd adalqarau
nix develop
pnpm --dir src/frontend install --frozen-lockfile
```

The current flake provides Go 1.26, Node.js 24 LTS, pnpm 11, Buf, sqlc, protobuf
generators, linters, and `just`.

### Run the backend

```bash
cd src/backend
cp .env.example .env
docker compose up -d --build
```

The API listens on `http://localhost:7000` by default. Review the example
environment file before using non-development credentials.

### Run the frontend

In another shell:

```bash
nix develop
just frontend-dev
```

The development URL is printed by Vite. Authentication uses Google OAuth; the
project does not implement its own username/password account system.

## Development commands

Run commands from the repository root inside `nix develop`:

| Command | Purpose |
| --- | --- |
| `just generate` | Generate backend and frontend code and format the result |
| `just format` | Format handwritten backend and frontend code |
| `just lint` | Run backend, SQL, protobuf, and frontend linters |
| `just test` | Run backend unit tests with coverage |
| `just build` | Build backend binaries and the frontend |
| `just release` | Run the complete local release preflight |
| `just --list` | Show scoped and internal commands |

Useful scoped checks include `just backend-test`, `just backend-lint`,
`just frontend-type-check`, `just frontend-lint`, and `just frontend-build`.

Generated Go protobuf, Connect, and sqlc output under
`src/backend/internal/{pb,db}` and generated frontend output under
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
and design discussions are welcome. External code contributions currently
require a contributor agreement, so please read [`CONTRIBUTING.md`](CONTRIBUTING.md)
before opening a pull request.

Report vulnerabilities privately as described in [`SECURITY.md`](SECURITY.md).

## License and commercial use

AdalQarau is **source-available**, not OSI-approved open-source software. The
source is distributed under the
[PolyForm Noncommercial License 1.0.0](LICENSE), which permits the
noncommercial uses described in that license.

Commercial use requires a separate written agreement. See
[`COMMERCIAL_LICENSE.md`](COMMERCIAL_LICENSE.md) and contact
[roman.vassilchenko.work@gmail.com](mailto:roman.vassilchenko.work@gmail.com).
Copyright and joint-licensor information is in [`NOTICE`](NOTICE).
