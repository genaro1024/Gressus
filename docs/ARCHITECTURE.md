# Architecture

Gressus now has a narrow, testable core instead of demo logic embedded in `main`.

## Runtime Shape

- `cmd/gressus` owns process concerns: demo data, error output, and JSON printing.
- `blockchain` owns deterministic domain behavior:
  - transaction type validation
  - canonical transaction hashing
  - Merkle root construction with odd-leaf duplication
  - block hashing and proof-of-work validation
  - chain append and chain validation

## Security Baseline

- Amounts use unsigned integer units instead of floats.
- Transaction IDs are hashes of canonical payloads without including mutable IDs.
- Blocks validate transaction IDs, Merkle roots, previous hashes, timestamps, and proof-of-work prefix.
- CI runs tests, `go vet`, `govulncheck`, and CodeQL.

## Next Architecture Decisions

- Replace demo addresses with signed account identities.
- Add persistent storage behind an interface before any network node work.
- Add a mempool package with deterministic transaction ordering.
- Add consensus interfaces before implementing peer-to-peer networking.
