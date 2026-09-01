# API guide

The Protocol Buffer files under [`src/protobuf/api`](../src/protobuf/api) are
the canonical API definitions. The running backend exposes the same unary RPCs
through Connect, gRPC, and JSON/HTTP transcoding. JSON routes come from
`google.api.http` annotations; do not maintain a separate handwritten HTTP
contract.

## Surface

The contract surface includes:

- 17 single-indicator services under `api/indicators/v1`;
- company-indicator and suspicious-contract analysis;
- home and visualization projections;
- export creation, status, download, and cancellation;
- authentication and user administration;
- operational administration and Telegram account connection.

Shared filters, pagination, sorting, evidence, dimensions, and procurement
entities live in `api/shared/v1`. Reuse them when their semantics match rather
than introducing domain-local copies.

Every product RPC defined under `src/protobuf/api` requires an Authula access
token in the standard header:

```text
Authorization: Bearer <access-token>
```

The server derives the user's roles and allowed regions from that token.
Administrative RPCs additionally require the administrator role. Request
fields must never be used as an authority source for either role or region.

The API listens on port `7000` by default. It also exposes `/health`, the gRPC
health service, and gRPC reflection. The exact JSON verb and path for an RPC
are documented beside that RPC in its `.proto` file.

## Using the contracts

The Buf module is named `buf.build/qaralabs/adalqarau-api` and depends on the
Google APIs module. The repository is the source of truth until publication of
the module in the Buf Schema Registry is automated.

Generate all consumers from the repository root inside `nix develop`:

```bash
just generate
```

Backend generation emits Go protobuf, Connect, gRPC-Gateway, validation, and
vtprotobuf code into `src/backend/internal/pb`. That directory is ignored and
is rebuilt locally and in CI. sqlc output in `src/backend/internal/db` follows
the same generated-at-build policy.

Frontend generation emits protobuf-es TypeScript into `src/frontend/proto`.
This output is committed so frontend builds can consume the exact reviewed
contract. Generated files must never be edited by hand.

After changing a contract, run:

```bash
just generate
just backend-lint
just frontend-type-check
```

See [compatibility](compatibility.md) before changing a released `v1` package.

## Public API artifacts roadmap

The repository does not yet publish a versioned OpenAPI document, generated
SDK, or Buf module as a release artifact. Before advertising any of those, the
release pipeline should reproducibly derive it from the tagged protobuf source
and publish it alongside the corresponding component release. Until then,
`.proto` files and their `google.api.http` annotations are authoritative.
