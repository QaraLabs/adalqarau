# AdalQarau API contracts

This directory is the canonical source for AdalQarau's versioned Protocol
Buffer contracts. It defines the Buf module
`buf.build/qaralabs/adalqarau-api`; the checked-in `buf.lock` pins external
schema dependencies.

## Layout

- `api/indicators/v1` contains one service for each of the 17 product
  indicators;
- `api/shared/v1` contains common filters, pagination, evidence, dimensions,
  and procurement entities;
- the other `api/*/v1` directories own their product or operational service.

The backend serves these definitions as Connect, gRPC, and transcoded JSON/HTTP
APIs. See the repository [API guide](../../docs/api.md) for the runtime surface
and generated-artifact policy, and the [compatibility policy](../../docs/compatibility.md)
before changing a released package.

## Development

From the repository root inside `nix develop`:

```bash
just generate
just backend-lint
just frontend-type-check
```

Update dependencies deliberately with `buf dep update` from this directory and
commit the resulting `buf.lock`. Generated Go and TypeScript files are
generator-owned and must not be edited directly.
