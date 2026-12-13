---
name: deploy
description: Deploy AdalQarau frontend, backend, or both through the repository GitHub and release-please workflows with local preflight checks. Use when the user asks to deploy, release, push to production, wait for release-please, or deploy the backend or frontend.
---

# Deploy

Use this skill for AdalQarau release follow-through.

## Decision

- Frontend-only change: run frontend preflight, commit with `feat(frontend): ...` or `fix(frontend): ...`, push `trunk`, wait for release-please, merge the frontend release PR, then wait for the release workflow to push `frontend-production`.
- Backend-only change: run backend preflight, commit with `feat(backend): ...` or `fix(backend): ...`, push `trunk`, wait for release-please, merge the backend release PR, then the release workflow starts the backend deployment (see Verify Deploy).
- Mixed change: run combined preflight, use the narrowest valid conventional scopes or split commits, push `trunk`, merge all relevant release-please PRs, then wait for the release workflow, which also starts the backend deployment.
- Do not create manual `trunk -> frontend-production` or `trunk -> backend-production` PRs unless the user explicitly asks. Current deploy topology is release-please driven: frontend release pushes `frontend-production`; a backend release triggers the deployment in the private `QaraLabs/adalqarau-backup` repository.

## Preflight

Start from repo root and inspect the tree:

```bash
git status --short
git branch --show-current
```

Preserve unrelated user changes. Stage only the files that belong to the deploy.

Run the checks that match the changed surface before committing. Prefer these exact commands because they mirror CI and catch formatting before GitHub does:

```bash
# frontend
cd src/frontend
pnpm install --frozen-lockfile
pnpm format
pnpm type-check
pnpm lint
pnpm format-check
pnpm build
```

```bash
# backend
pnpm backend:format
pnpm backend:generate
pnpm backend:lint
pnpm backend:test
pnpm backend:build
```

```bash
# mixed or unclear surface
pnpm generate
pnpm format
pnpm lint
pnpm test
pnpm build
```

If `format`, `lint`, or generation changes files, inspect the diff, include intended changes in the same commit, and rerun the relevant check command. Do not push while `git status --short` contains unexpected files.

## Commit And Push

Commit from `trunk` using release-please compatible messages:

- `feat(frontend): ...`
- `fix(frontend): ...`
- `feat(backend): ...`
- `fix(backend): ...`
- `chore(frontend): ...` only for non-user-visible frontend release work
- `chore(backend): ...` only for non-user-visible backend release work

Then push and wait for the push-triggered release-please workflow:

```bash
git push origin trunk
gh run list --branch trunk --limit 5
gh run watch <release-please-run-id> --exit-status
```

If release-please does not create or update a PR, inspect `.release-please/config.json`, the commit message, and the workflow logs before attempting a manual deploy.

## Release PRs

Find the release-please PRs:

```bash
gh pr list --state open --json number,title,headRefName,baseRefName,url,mergeStateStatus
```

Expected release heads include:

- `release-please--branches--trunk--components--frontend`
- `release-please--branches--trunk--components--backend`

Before merging a release PR, confirm it is clean and its checks are complete:

```bash
gh pr view <pr-number> --json title,mergeStateStatus,statusCheckRollup,url
```

Merge release-please PRs with squash unless repo policy says otherwise:

```bash
gh pr merge <pr-number> --squash --delete-branch=false
```

After each merge, a new `Release, please` run starts on `trunk`. Watch it to completion:

```bash
gh run list --branch trunk --limit 10
gh run watch <run-id> --exit-status
```

For frontend deploy, the successful release run must include `release-frontend`, which pushes `frontend-production`. For backend deploy, it must include `deploy-backend`.

## Verify Deploy

Frontend:

```bash
gh run list --limit 20
git ls-remote --heads origin frontend-production
```

Confirm the release workflow reported `release-frontend` success. If Cloudflare deployment is outside GitHub Actions, verify the live site manually with Playwright or browser DevTools for the changed route.

Backend:

```bash
# the release run starts this itself; to redeploy by hand:
# gh workflow run backend-docker.yml -R QaraLabs/adalqarau-backup -f version=<version>
gh run list -R QaraLabs/adalqarau-backup --workflow backend-docker.yml --limit 10
gh run watch -R QaraLabs/adalqarau-backup <run-id> --exit-status
curl -fsS https://api.adalqarau.kz/health
```

If a backend deploy fails, inspect `[backend] Docker Build` logs first. Do not
connect to a production host unless the user explicitly requests an
operator-level check and provides an approved access path. Never print
credentials or `.env` values.

## Failure Handling

- If CI formatting fails, run `cd src/frontend && pnpm format-check`; if needed run `pnpm format`, commit the formatting fix to `trunk`, push, and restart from release-please.
- If the conventional PR title check fails, create a new PR or edit the title to a conventional form such as `chore(frontend): deploy analytics improvements`; do not merge failed PRs.
- If a PR was merged before checks completed and checks later failed, treat it as a bad deploy attempt: fix the root cause on `trunk`, push, and deploy through release-please again.
- Never force-push production branches unless the workflow explicitly did it and the repository workflow owns that branch update.
