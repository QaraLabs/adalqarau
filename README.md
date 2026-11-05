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
| Backend   | Go, Connect RPC/gRPC, PostgreSQL, ClickHouse, sqlc, RustFS storage    |
| Frontend  | React 19, TanStack Start/Router/Query/Form, Tailwind CSS 4, shadcn/ui |
| Contracts | Protocol Buffers, Buf                                                 |
| Tooling   | pnpm, Docker Compose                                                  |
| Research  | LaTeX (LuaLaTeX, Biber), Typst, Python                                |

## Repository layout

```text
.
├── src/backend/       Go API, jobs, the analytics service, migrations, and
│                      local infrastructure
├── src/frontend/      React application
├── src/protobuf/      Shared API contracts
├── infra/             Self-hosting Compose and PostgreSQL configuration
├── research/          Theses, publications, reports, and research data
├── .agents/skills/    Project skills for coding agents
└── package.json       Build, generation, verification, and thesis commands
```

See [`CONTEXT.md`](CONTEXT.md) for the domain language and invariants. More
focused documentation lives beside each part of the codebase:

- [`docs/README.md`](docs/README.md)
- [`src/backend/README.md`](src/backend/README.md)
- [`src/backend/internal/analytics/README.md`](src/backend/internal/analytics/README.md)
- [`src/frontend/AGENTS.md`](src/frontend/AGENTS.md)
- [`src/protobuf/AGENTS.md`](src/protobuf/AGENTS.md)
- [`infra/README.md`](infra/README.md)
- [`research/README.md`](research/README.md)

## Getting started

### Toolchain

Every command runs through the root `package.json` (`pnpm run` lists them).
Root scripts are shell one-liners and need no `pnpm install`; frontend
dependencies live in `src/frontend`. On macOS with Homebrew:

```bash
# Product: Go, Node.js, pnpm, code generation, linters, Docker
brew install go node pnpm buf sqlc protolint golangci-lint colima docker docker-compose
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
go install connectrpc.com/connect/cmd/protoc-gen-connect-go@v1.21.0
go install github.com/gojuno/minimock/v3/cmd/minimock@v3.4.7
go install golang.org/x/tools/cmd/goimports@v0.50.0
# squawk (migration linter) has no Homebrew formula; use the release binary
mkdir -p ~/.local/bin
gh release download -R sbdchd/squawk -p squawk-darwin-arm64 -O ~/.local/bin/squawk
chmod +x ~/.local/bin/squawk

# Research: theses and publications
brew install typst cairo poppler python shellcheck latexindent
```

Put `$(go env GOPATH)/bin` and `~/.local/bin` on `PATH`. CI pins the same
generator versions and golangci-lint v2.13.2 in
[`setup-ci-deps`](.github/actions/setup-ci-deps/action.yml); a newer local
golangci-lint may report additional findings. Docker Desktop can replace
Colima (`colima start` before using Compose).

Roman's thesis also needs a TeX distribution with LuaLaTeX and Biber: either
`brew install texlive` (about 4.5 GB) or a minimal
[TinyTeX](https://yihui.org/tinytex/) with the packages listed in
[its README](research/roma/master-thesis/README.md#build). Then create the
thesis Python environment with `pnpm research:setup`.

The versions in use are Go 1.26+, Node.js 26, and pnpm 11.

### First run

```bash
git clone https://github.com/QaraLabs/adalqarau.git
cd adalqarau
pnpm bootstrap
```

`pnpm bootstrap` creates `src/backend/.env` from the example and installs the
frontend dependencies.

### Run the backend

Edit `src/backend/.env`, replacing every `replace-with-...` placeholder, then:

```bash
pnpm backend:up
```

This checks the configuration, starts PostgreSQL, PgBouncer, RustFS,
ClickHouse, and the analytics service, applies migrations, and builds and
starts the API. `pnpm backend:logs` follows the API log and `pnpm backend:down`
stops the stack. The API listens on `http://localhost:7000` by default. Review the example
environment file before using non-development credentials.

### Run the frontend

In another shell:

```bash
pnpm frontend:dev
```

The development URL is printed by Vite. Authentication uses Google OAuth; the
project does not implement its own username/password account system.

## Development commands

Run commands from the repository root:

| Command         | Purpose                                                  |
| --------------- | -------------------------------------------------------- |
| `pnpm generate` | Generate backend, the analytics service, and frontend code and format it |
| `pnpm format`   | Format handwritten backend, the analytics service, and frontend code     |
| `pnpm lint`     | Run backend, the analytics service, SQL, protobuf, and frontend linters  |
| `pnpm test`     | Run backend, the analytics service, and frontend tests                   |
| `pnpm build`    | Build backend and analytics binaries and the frontend        |
| `pnpm release`  | Run the complete local release preflight                 |
| `pnpm run`      | Show available commands                                  |

Useful scoped checks include `pnpm backend:test`, `pnpm backend:lint`,
`pnpm frontend:test`, `pnpm frontend:type-check`, `pnpm frontend:lint`, and
`pnpm frontend:build`.

Generated Go protobuf, Connect, and sqlc output under
`src/backend/internal/{pb,db}`, and generated frontend output under
`src/frontend/{proto,src/paraglide}` must be regenerated with `pnpm generate`, not
edited by hand.

After changing a `.proto` file, run:

```bash
pnpm generate
pnpm backend:lint
pnpm frontend:type-check
```

## Research

[`research/`](research/README.md) holds the master's theses, publications,
reports, and research data built on AdalQarau. Thesis commands:

| Command                  | Purpose                                              |
| ------------------------ | ---------------------------------------------------- |
| `pnpm research:setup`    | Create the Python environment for Roman's thesis     |
| `pnpm thesis:roma`       | Build Roman's dissertation PDF and CSV supplements   |
| `pnpm thesis:roma:watch` | Rebuild Roman's dissertation on change               |
| `pnpm thesis:alex`       | Build Alexandr's thesis PDF                          |
| `pnpm thesis:alex:watch` | Rebuild Alexandr's thesis on change                  |
| `pnpm research:build`    | Build both theses                                    |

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
