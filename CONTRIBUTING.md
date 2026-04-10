# Contributing

## Workflow

1. Branch from `develop` for features.
2. Keep pull requests focused and small.
3. Add or update tests for behavior changes.
4. Wait for CI and CodeQL before merging.

## Local Checks

```bash
go test ./...
go vet ./...
gofmt -w .
```

## Commit Scope

Prefer focused commits that describe the behavior change, for example:

```text
Add chain validation for previous block hashes
```
