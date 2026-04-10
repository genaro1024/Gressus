# Roadmap

## Phase 0: Functional Bootstrap

- Domain package for transactions, Merkle roots, blocks, and chains.
- CLI demo that creates and prints a small chain.
- Tests for validation, linking, tamper detection, and Merkle determinism.
- GitHub Actions, Dependabot, CodeQL, release workflow, and project triage scaffold.

## Phase 1: Cryptographic Integrity

- Add Ed25519 wallet keys and signed transactions.
- Add replay protection with account nonces.
- Define canonical serialization as a stable public contract.
- Add fuzz tests for transaction and block validation.

## Phase 2: Node Foundations

- Add persistent storage for blocks and chain metadata.
- Add mempool validation and deterministic ordering.
- Add RPC read endpoints for block, transaction, and chain state.
- Add integration tests that start a local node process.

## Phase 3: Consensus And Networking

- Define the consensus interface and validator lifecycle.
- Add peer discovery and gossip protocol.
- Add fork choice rules and block finality strategy.
- Add adversarial tests for invalid blocks and malformed peers.

## Phase 4: Release Maturity

- Protect `main` and `develop` with required CI checks.
- Use signed tags for releases.
- Publish release checksums and SBOM artifacts.
- Add deployment environments for staging and production.
