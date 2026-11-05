# Repository agent guide

These instructions apply across the repository. A closer `AGENTS.md` takes
precedence in its subtree.

Read [`README.md`](README.md) for setup, commands, and generated-file policy.
Read [`CONTEXT.md`](CONTEXT.md) before changing domain behavior. Its system
invariants are requirements, not background information.

## Research context

AdalQarau is the shared product and empirical base for Roman Vassilchenko's
and Alexandr Tyulkov's master's theses and related publications. Read
[the research guide](docs/research.md) when work affects research methods,
visual analytics, evaluation, or claims used in academic writing.

- Roman's thesis concerns anomaly analysis and detection.
- Alexandr's thesis concerns data analysis and visual representation methods
  for interpreting anomalies, including their academic evaluation.
- Product behavior lives in `src/`. Thesis manuscripts, publications, reports,
  and study-specific evidence live under [`research/`](research/README.md);
  each thesis has its own `AGENTS.md` that applies in its subtree.
- Never edit frozen material: the published IEEE SIST article in
  `research/publications/ieee-sist-2026/` and Roman's bachelor thesis in
  `research/roma/bachelor-thesis/`.
- Judicial originals and other research evidence may contain personal data.
  Never copy it into product code, fixtures, logs, or public documents.
- Preserve the distinction between a proposed method, implemented behavior,
  and an evaluated result. Record data snapshots and implementation revisions
  when a change affects reproducibility; do not invent academic results.

## Before editing

- Treat the prompt as the specification, then verify assumptions against the
  repository.
- Inspect callers, tests, and adjacent implementations before changing code.
- Check `.agents/skills` and use the most specific skill that matches the task.
  Load more than one only when the work spans separate concerns.
- Preserve unrelated worktree changes. Never expose secrets or private data.

## Engineering rules

- Make the smallest complete change at the owner of the behavior. Fix shared
  causes instead of patching each symptom.
- Keep it simple. Do not add abstractions, configuration, dependencies, or
  fallback paths for hypothetical future needs.
- Do not preserve obsolete internal paths unless the task requires a transition.
  Public contracts and released data remain subject to their compatibility
  rules.
- Prefer established project dependencies, then standard-library or platform
  features. Explain any new dependency.
- Use types to carry guarantees. Do not hide uncertainty with `any`, unchecked
  casts, stringly typed data, or handwritten copies of generated types.
- Comment intent, constraints, and non-obvious behavior. Update nearby comments
  when their assumptions change. Protobuf comments are public API docs.
- Do not add fake controls, placeholder behavior, AI attribution, generated-by
  footers, or co-author trailers.

## Ownership boundaries

- `src/protobuf` owns shared API contracts.
- `src/backend/internal/analytics` (process `cmd/analytics`) owns ClickHouse, the
  procurement facts stored in it, and what each indicator computed there
  means. `src/backend/proto` owns the contract between the API and the analytics service.
  Nothing else connects to ClickHouse, and the API never imports
  `internal/analytics`: it talks to the separate process over Connect. See
  [`src/backend/internal/analytics/README.md`](src/backend/internal/analytics/README.md).
- `src/backend/internal/model` owns domain types and policy.
- `src/backend/internal/auth`, `admin`, `exports`, `telegram`, and `syncing` each
  own one feature in a single package: its Connect handlers, use cases, and
  persistence. A feature never imports another; bootstrap wires them.
- For the remaining domains, `src/backend/internal/service` owns use cases and
  outbound ports, and `src/backend/internal/app` adapts Connect requests and
  protobuf messages.
- `src/backend/internal/repository` and `src/backend/internal/adapter` implement
  persistence and external integrations. `internal/adapter/analytics` is the only
  backend package that uses the generated analytics types.
- `src/backend/internal/bootstrap` and `src/backend/cmd` compose processes. Core
  packages must not depend on them.
- `src/frontend/src/lib/api` owns reusable API calls and query keys.
- `src/frontend/src/routes` owns route composition. Keep route-local components
  local until another area uses them.
- `src/frontend/src/components/ui` is for shadcn primitives and direct
  extensions, not domain components.

Keep business rules out of transport handlers, database mapping, and visual
components. Extend the existing owner instead of creating a parallel path.

## Go

- Pass `context.Context` through I/O and service boundaries.
- Return errors with operation context. Do not log and return the same error.
- Keep `cmd/*` thin and put wiring in `internal/bootstrap`.
- Prefer table-driven tests when several cases exercise the same behavior.

## TypeScript and React

- Keep TypeScript strict and prefer inferred types.
- Use TanStack Query for server state and TanStack Form with shared shadcn
  `Field` primitives for forms.
- Adapt the local UI kit before adding bespoke primitives. Do not wrap a base
  component unless the wrapper owns real behavior or policy.
- Prefer compound components and children for visible content. Keep navigation
  at the call site rather than passing routes into presentational components.
- Put non-visual formatting and grouping helpers in `src/lib`.
- Localize user-facing strings through Paraglide.
- Preserve accessibility, keyboard-visible interactions, and explicit
  responsive overflow behavior.

## Contracts and data

- Evolve released `v1` protobuf contracts additively. Never reuse removed field
  numbers or names.
- Released migrations are forward-only and immutable.
- Derive authorization from authenticated context, never request fields.
- Keep risk output explainable and backed by evidence. A risk signal is not a
  legal finding.

## Verification

Start with the narrowest relevant check and expand with risk. Changes to shared
contracts, authentication, migrations, concurrency, or release paths require
checks across every affected boundary. Run `pnpm format` after editing product source.
If a required check cannot run, state why and identify the remaining risk.
