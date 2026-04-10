# Gressus

Gressus is a small Go blockchain prototype focused on deterministic block hashing, Merkle roots, transaction validation, and a minimal proof-of-work loop.

## Run

```bash
go run ./cmd/gressus
```

The command creates a genesis mint transaction, mines a second block, validates the chain, and prints the chain as JSON.

## Test

```bash
go test ./...
```

The CI pipeline also runs formatting checks, `go vet`, race-enabled tests, and `govulncheck`.

## Architecture

- `cmd/gressus`: runnable CLI demo.
- `blockchain`: domain package for transactions, Merkle roots, blocks, mining, and chain validation.
- `.github/workflows`: CI, CodeQL, release, and project triage automation.
- `docs`: roadmap, architecture notes, and GitHub operating model.

## Branch Model

- `main`: stable branch, protected by CI and release tags.
- `develop`: integration branch for validated increments.
- `codex/bootstrap-functional-chain`: current bootstrap feature branch.
- `release/v0.1.0`: stabilization branch once the bootstrap work is accepted.

See `docs/ROADMAP.md` for the maturity plan.
