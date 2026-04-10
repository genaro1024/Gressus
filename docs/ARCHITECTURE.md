# Architecture

Gressus is now oriented to a lightweight Domain-Driven Design structure.

## Bounded Context

The current bounded context is `ledger`.

It models the core language of the prototype:

- `Transaction`
- `Block`
- `Chain`
- `Address`
- `AssetSymbol`
- `TransactionType`
- hashing and Merkle-root rules

## Layer Shape

- `internal/domain/ledger`
  - entities: `Transaction`, `Block`
  - aggregate root: `Chain`
  - value objects: `Address`, `AssetSymbol`, `Hash`, `TransactionType`
  - domain rules: transaction validation, Merkle construction, proof-of-work, block-chain consistency

- `internal/application/bootstrap`
  - application service that coordinates the demo use case
  - creates domain objects and executes aggregate behavior
  - contains no hashing or chain-consistency rules

- `internal/infrastructure/persistence/mdbxstore`
  - MDBX repository adapter for the `Chain` aggregate
  - stores chain metadata separately from blocks indexed by height and hash
  - uses a `!cgo` stub in portable builds so the application can still run without the native storage engine
  - is validated in CI on Linux and Windows so the persistence path does not become platform-specific by accident
  - remains outside the domain so the model does not depend on the storage engine

- `cmd/gressus`
  - primary adapter
  - translates process input/output into an application call

## Why This DDD Cut

This project is still early, so the goal is not full ceremony. The goal is to protect the domain model from delivery concerns.

That means:

- domain invariants live in the domain
- the application layer orchestrates use cases
- adapters stay thin
- future persistence and RPC can arrive as secondary adapters without contaminating the model
- persistence ports live at the domain boundary and are implemented in infrastructure

## Security Baseline

- Amounts use unsigned integer units instead of floats.
- Transaction IDs are hashes of canonical payloads without including mutable IDs.
- Blocks validate transaction IDs, Merkle roots, previous hashes, timestamps, and proof-of-work prefix.
- MDBX persistence writes chain metadata and blocks in a single transactional update.
- CI runs tests, `go vet`, `govulncheck`, and CodeQL.

## Next Architecture Decisions

- Introduce signed identities as richer value objects.
- Add a mempool subdomain or service once pending transactions exist.
- Add consensus interfaces before implementing peer-to-peer networking.
