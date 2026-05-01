# Gressus

Gressus is a Go blockchain prototype now oriented around a light DDD structure: an explicit domain model, an application use case layer, and thin adapters.

It now includes a deterministic smart-contract engine with state-root commits per block. The first built-in contract template is `escrow`, and the engine is designed to stay easy to extend without exposing a general-purpose VM.

## Run

```bash
go run ./cmd/gressus
```

The command invokes an application service that creates the demo chain end to end: genesis funding, audit-validator registration, contract-audit quorum, audited contract deployment, contract execution, and final chain validation.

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

## Smart Contracts

- Transaction types now include `contract_deploy` and `contract_call`.
- Block hashes commit a `state_root` so contract execution becomes part of chain validation.
- The execution model is deterministic and template-based for safer integration and faster replay.
- The initial built-in template is `escrow`, with owner/arbiter authorization and release/refund flows.

## Contract Audits

- Audited publication is modeled on-chain with `audit_validator_register`, `contract_audit_request`, and `contract_audit_attestation`.
- Contract-audit validators must stake GRS, register an `https://` domain, and provide a KYC proof with provider, subject hash, credential hash, and expiration before they can attest.
- A contract template cannot be deployed until it has 10 positive audit attestations for the same template hash and policy version.
- Audit fees are consumed when the request is opened and are paid out incrementally to validators who submit attestations.
- Audit requests remain pending while quorum is still mathematically reachable; they are only rejected once the remaining eligible validators can no longer produce the minimum approvals.

## Challenges And Slashing

- Approved templates can be disputed on-chain with `contract_audit_challenge` and `contract_audit_challenge_attestation`.
- A sustained challenge revokes the approved `template hash`, which prevents any new deployments that rely on that approval.
- When a challenge is sustained, the original approvers are slashed from their staked collateral and the challenger receives the slashed amount.
- Challenge fees are also consumed and distributed to challenge attesters, so post-approval review remains economically incentivized.
- Challenge attestations follow the same quorum rule: they stay pending while quorum is still reachable and only reject once a successful revocation is no longer possible.

## Branch Model

- `main`: stable branch, protected by CI and release tags.
- `develop`: integration branch for validated increments.
- `codex/bootstrap-functional-chain`: current bootstrap feature branch.
- `release/v0.1.0`: stabilization branch once the bootstrap work is accepted.

See `docs/ROADMAP.md` for the maturity plan.
