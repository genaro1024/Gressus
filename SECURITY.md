# Security Policy

Gressus is an early prototype and must not be used to secure real assets.

## Reporting

Please report security issues privately through GitHub security advisories when the repository is configured for private vulnerability reporting.

## Baseline Controls

- CodeQL runs on pushes and pull requests.
- `govulncheck` runs in CI.
- Dependabot checks Go modules and GitHub Actions.
- Release builds are generated from version tags.

## High-Risk Areas

- Unsigned transactions.
- No persistent storage integrity checks yet.
- No peer-to-peer networking threat model yet.
- No formal consensus implementation yet.
