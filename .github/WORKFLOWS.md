# Workflow Chain Documentation

This repository uses a three-stage CI/CD pipeline:

## 1. Lint and Test (`lint.yaml`)
**Triggers:** Push to main/master, Pull Requests
- Runs Go linting with golangci-lint
- Executes tests with race detection
- Verifies code formatting
- Builds both API and cronjobs

## 2. Build and Publish (`publish.yaml`)
**Triggers:** After successful lint workflow, releases, manual dispatch
- Builds Docker image
- Pushes to GitHub Container Registry
- Tags with branch name or release version

## 3. Auto Deploy (`auto-deploy.yaml`)
**Triggers:** Push to main branch
- Waits for publish workflow to complete
- Deploys to Ninkear self-hosted runner
- Runs `make deploy` in `/home/rovasilchenko/daca-api`

## Workflow Chain
```
Code Push → Lint & Test → Build & Publish → Deploy
```

## Status Badges
Add these to your README.md:

```markdown
[![Lint and Test](https://github.com/daca-project/daca-api/actions/workflows/lint.yaml/badge.svg)](https://github.com/daca-project/daca-api/actions/workflows/lint.yaml)
[![Build and Publish](https://github.com/daca-project/daca-api/actions/workflows/publish.yaml/badge.svg)](https://github.com/daca-project/daca-api/actions/workflows/publish.yaml)
[![Auto Deploy](https://github.com/daca-project/daca-api/actions/workflows/auto-deploy.yaml/badge.svg)](https://github.com/daca-project/daca-api/actions/workflows/auto-deploy.yaml)
```

## Configuration Files
- `.golangci.yml` - Linting configuration with custom rules
- `Makefile` - Contains deployment commands
- `docker-compose.yaml` - Container orchestration

## Manual Triggers
All workflows can be triggered manually via GitHub Actions UI using `workflow_dispatch`.
