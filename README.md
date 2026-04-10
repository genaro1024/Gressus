# Gressus

Gressus is a Go blockchain prototype now oriented around a light DDD structure: an explicit domain model, an application use case layer, and thin adapters.

## Run

```bash
go run ./cmd/gressus
```

The command invokes an application service that creates a genesis mint transaction, mines a second block, validates the chain, and prints the aggregate as JSON.

## Test

```bash
go test ./...
```

The CI pipeline also runs formatting checks, `go vet`, race-enabled tests, Windows/Linux smoke tests, and `govulncheck`.

## Architecture

- `internal/domain/ledger`: bounded context with entities, value objects, and aggregate behavior.
- `internal/application/bootstrap`: application service that orchestrates the demo flow.
- `internal/infrastructure/persistence/mdbxstore`: MDBX persistence adapter for the ledger aggregate.
- `cmd/gressus`: CLI adapter.
- `.github/workflows`: CI, CodeQL, release, and project triage automation.
- `docs`: roadmap, architecture notes, and GitHub operating model.

## Persistence

When CGO and a C compiler are available, the CLI stores the chain in MDBX under `data/mdbx` by default.

Portable builds without CGO still run, but they fall back to the in-memory repository instead of MDBX.

### Linux native MDBX

```bash
./scripts/test-mdbx.sh test
./scripts/test-mdbx.sh run
```

### Windows native MDBX

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\test-mdbx.ps1 -Mode test
powershell -ExecutionPolicy Bypass -File .\scripts\test-mdbx.ps1 -Mode run
```

On Windows, the recommended compiler setup is LLVM/Clang, preferably through MSYS2 `CLANG64`.

You can override the path with:

```bash
GRESSUS_DATA_DIR=./data/mdbx go run ./cmd/gressus
```

See `docs/MDBX.md` for the platform matrix and compiler setup details.

## Branch Model

- `main`: stable branch, protected by CI and release tags.
- `develop`: integration branch for validated increments.
- `codex/bootstrap-functional-chain`: current bootstrap feature branch.
- `release/v0.1.0`: stabilization branch once the bootstrap work is accepted.

See `docs/ROADMAP.md` for the maturity plan.
