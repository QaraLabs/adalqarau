# Release process

The backend and frontend are separate release-please components. Their current
versions are recorded in `.release-please/manifest.json`, and each keeps its own
changelog:

- [`src/backend/CHANGELOG.md`](../src/backend/CHANGELOG.md);
- [`src/frontend/CHANGELOG.md`](../src/frontend/CHANGELOG.md).

Release Please reads Conventional Commit subjects on `trunk`, opens independent
release pull requests, updates the relevant changelog and version files, and
creates `backend-vX.Y.Z` or `frontend-vX.Y.Z` tags after a release pull request
is merged. A change that affects both components may therefore produce two
different versions.

## Before merging a release

Run the repository preflight with the development tools available on `PATH`:

```bash
pnpm release
```

This regenerates and formats code, runs the linters and backend tests, and
builds both components. Contract and migration changes also require the
compatibility checks described in [compatibility.md](compatibility.md).

Release notes must call out incompatible operational requirements, migration
ordering, new environment variables, security impact, and any manual upgrade
step. Do not describe a planned artifact as published until the tagged release
actually contains it.

## Current deployment path

The existing workflow is also the production deployment path:

- a frontend release advances the `frontend-production` branch, which triggers
  the configured Cloudflare build;
- a backend release only tags the version; the release workflow then starts a
  private deployment workflow that builds a tagged
  image into the deployment's local registry, performs migration preflight and
  backup preparation, applies forward migrations, and starts the candidate;
- workload rollback is available only before a forward migration starts. After
  that boundary, recovery keeps the compatible candidate schema/application
  path rather than reversing database history.

### When a release changes the analytics tables

The published analytics build stays the one the previous release computed until
the next build. Reads that need a new column answer that the data is being
recalculated, and everything else keeps working; see
[Releases and builds](../src/backend/internal/analytics/README.md#releases-and-builds).

Release:

1. Deploy the backend. The analytics service starts before the API. An
   interrupted build is not continued by the new release.
2. Within ten minutes `monitor_operations` starts `build_analytics`. To save
   those minutes, start the job in the administration interface.
3. Wait until the build is published, then release the frontend. A build that
   fails publishes nothing, and the reads that need a new column go on
   answering that the data is being recalculated. In that case do not release
   the frontend. Read the error of the job in the administration interface and
   roll the backend back unless a fix is at hand.

Roll back:

1. Return the frontend first, to the previous deployment of the Cloudflare
   Worker (its Deployments page, or `wrangler rollback`). The
   `frontend-production` branch can stay where it is: the next release moves
   it.
2. Deploy the previous backend image by starting the private deployment
   workflow with the previous version. A release keeps the columns the one
   before it reads, so reads work at once whether or not the newer build was
   published.
3. Start `build_analytics` in the administration interface, so that the numbers
   are again those of the previous release's definitions. The start is
   automatic only when the build lacks something the running release reads,
   and never in backend 3.0.7 and earlier.

These workflows are installation-specific. Self-hosters should use
[`infra`](../infra/README.md) and supply their own protected environment,
registry, DNS, OAuth, and external-service credentials.

## Public distribution roadmap

The project does not yet claim the following public release artifacts. Add them
only when the workflow creates and verifies them reproducibly:

- multi-architecture backend images in GHCR, tagged by immutable semantic
  version and digest;
- release checksums;
- SPDX or CycloneDX SBOMs for shipped images and distributable bundles;
- signed images and build provenance/attestations;
- versioned protobuf and OpenAPI artifacts.

Public artifact publication should be separate from production deployment so a
release can be consumed by self-hosters without access to project production
infrastructure.
