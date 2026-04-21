---
name: deploy-backend
description: Deploy backend to production via GitHub Actions. Handles release-please PR merge, waits for tag creation, triggers Docker build+deploy workflow, and monitors until healthy.
---

Deploy backend to production. Steps:

## 1. Check for pending release PR

```bash
gh pr list --repo QaraLabs/adalqarau --label "autorelease: pending"
```

If a release PR exists — merge it (squash):
```bash
gh pr merge <NUMBER> --repo QaraLabs/adalqarau --squash
```

## 2. Wait for release-please to create the tag

After merging, release-please runs and creates the git tag + GitHub release.

Poll until the new release appears (max ~60s):
```bash
gh release list --repo QaraLabs/adalqarau --limit 3
```

The new release will be `backend: vX.Y.Z` with tag `backend-vX.Y.Z`.

## 3. Trigger Docker Build + Deploy workflow

```bash
gh workflow run backend-docker.yml \
  --repo QaraLabs/adalqarau \
  --field version=X.Y.Z
```

(version without `backend-v` prefix, e.g. `1.26.1`)

## 4. Monitor the workflow run

```bash
gh run list --repo QaraLabs/adalqarau --workflow backend-docker.yml --limit 3
```

Watch for the run to complete. Poll every 15s until status is `completed`.

```bash
gh run view <RUN_ID> --repo QaraLabs/adalqarau
```

## 5. Verify deployment

```bash
ssh aq "docker ps --format 'table {{.Names}}\t{{.Status}}' | grep daca"
ssh aq "docker logs --tail=20 daca-prod-api 2>&1"
```

Check that:
- All containers are `Up` and healthy
- No 5xx errors in recent logs (token expiry errors are OK)

## Notes

- The workflow runs on a **self-hosted runner** on the production server itself
- Build context: `~/adalqarau/adalqarau/src/backend/` (checked out from tag)
- Image pushed to local registry: `localhost:5000/daca-backend:latest`
- Deploy uses `--no-build` — only pulls from local registry
- If the workflow_dispatch doesn't find a matching tag, it means release-please hasn't finished yet — wait longer
- `infra/stage/postgres/Dockerfile` must exist for the db service build (it's copied to `~/adalqarau/postgres/`)
