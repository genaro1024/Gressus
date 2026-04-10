# GitHub Operations

## Actions

- `CI`: runs on pushes and pull requests to `main`, `develop`, and `release/**`.
- `CodeQL`: runs static analysis for Go security issues.
- `Release`: builds cross-platform binaries when a `v*.*.*` tag is pushed.
- `Project Triage`: can add new issues and pull requests to a GitHub Project when configured.

## Dependabot

Dependabot checks Go modules and GitHub Actions weekly.

## Project Setup

The repository is ready for GitHub Projects automation, but the workflow needs these repository settings:

- Repository variable: `GH_PROJECT_URL`
- Repository secret: `ADD_TO_PROJECT_PAT`

The token needs permission to write to the target project. Once configured, new issues and pull requests are added to the project automatically.

## Branches

- `main`: production-ready history.
- `develop`: integration branch.
- `codex/bootstrap-functional-chain`: current feature branch.
- `release/v0.1.0`: release hardening branch after bootstrap acceptance.
