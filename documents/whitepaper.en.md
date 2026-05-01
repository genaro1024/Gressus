# Gressus Whitepaper

Version: repository-aligned draft  
Status: bootstrap prototype with implemented Phase 0 capabilities and roadmap-defined future phases  
Updated: 2026-04-19

## Abstract

Gressus is a Go-based blockchain prototype built around deterministic state transitions, template-based smart contracts, and an on-chain audit layer that governs contract publication before deployment. Instead of exposing a general-purpose virtual machine, Gressus constrains execution to explicit contract templates whose exact template hash must first be approved by registered audit validators. This narrows the execution surface, simplifies replay and validation, and makes contract publication itself part of the ledger.

The current repository already implements a meaningful end-to-end flow: genesis minting, block mining, transaction validation, Merkle roots, state-root commitments, deterministic contract deployment and calls, audit-validator registration with stake and KYC metadata, audited template approval, post-approval challenges, validator slashing, CLI execution, and MDBX-backed persistence when native support is available. This whitepaper describes that implemented core in detail and clearly distinguishes it from the roadmap items that are planned but not yet shipped.

## Status And Scope

This document is intentionally aligned to the repository as it exists today.

| Area | Current status |
| --- | --- |
| DDD-oriented ledger core | Implemented |
| Block mining and validation | Implemented |
| Merkle-root and state-root commitments | Implemented |
| Template-based smart contracts | Implemented |
| Built-in `escrow` template | Implemented |
| On-chain contract audit workflow | Implemented |
| Challenge, revocation, and slashing | Implemented |
| MDBX persistence adapter | Implemented |
| CLI bootstrap demo | Implemented |
| Ed25519 signatures | Planned |
| Replay protection with nonces | Planned |
| Stable public canonical serialization contract | Planned |
| RPC read API | Planned |
| Mempool and node process integration | Planned |
| Peer-to-peer networking | Planned |
| Consensus interface and fork-choice rules | Planned |
| Release hardening and SBOM/checksum pipeline | Planned |

## Problem Statement

Many blockchain systems optimize for unrestricted programmability first and try to recover safety later. That tradeoff often increases replay complexity, widens the validation surface, and makes it harder to reason about consensus-critical execution.

Gressus takes a different approach:

- deterministic execution is preferred over unrestricted programmability
- contract publication is gated by explicit on-chain audit approvals
- protocol state must be easy to replay from genesis
- domain rules should live in a clean core model, not in adapters
- storage and delivery concerns should remain replaceable

The result is a narrower but more auditable system: contract execution is template-based, approval is tied to a specific template hash, and approved templates can later be challenged and revoked if they are shown to be unsafe.

## Design Principles

### 1. Determinism Before Flexibility

Consensus-critical behavior must be replayable from the transaction stream. Gressus therefore favors explicit state transitions and template handlers over a general-purpose VM.

### 2. Auditability Before Publication

Smart contracts are not published directly into the system without prior approval. A template must first pass an on-chain audit process tied to a concrete template hash and policy version.

### 3. Small Trusted Surface

The system tries to avoid ambiguous execution semantics. Transactions, blocks, contract state, audit records, and approvals are all modeled explicitly in the domain.

### 4. Domain-Driven Structure

The core ledger is organized as a bounded context. Application orchestration, CLI delivery, and persistence are separate layers rather than mixed into the model.

### 5. Portable But Upgradeable Runtime

The same application can run with an in-memory repository in portable mode or with MDBX when native tooling is available. This makes development easier without freezing the architecture around a temporary storage choice.

## System Overview

At a high level, Gressus works as follows:

1. Transactions are created and validated as explicit domain objects.
2. Transactions are grouped into blocks.
3. Each block commits both a Merkle root for transaction integrity and a `state_root` for deterministic post-execution state.
4. Chain validation replays the ledger from genesis, re-executes transactions, recomputes the state root for every block, and rejects any mismatch.
5. Smart contract deployment is only allowed when the referenced template hash has already been approved by the on-chain audit subsystem.
6. Approved templates can later be challenged; a sustained challenge revokes the approval and slashes the original approvers.

This creates two layers of safety:

- data integrity through chained blocks, hashes, Merkle roots, and state roots
- publication integrity through audit approval, challenge, and revocation

## Architecture

Gressus is structured as a lightweight DDD system with a single current bounded context: `ledger`.

### Domain Layer

`internal/domain/ledger`

This is the protocol core. It contains:

- entities such as `Transaction`, `Block`, and `Contract`
- the `Chain` aggregate root
- value objects such as `Address`, `AssetSymbol`, `Hash`, and `TransactionType`
- the deterministic state-transition engine
- contract execution rules
- audit-validator, audit-request, and challenge rules

### Application Layer

`internal/application/bootstrap`

This layer orchestrates the demo use case. It builds a full demo chain from genesis through audit approval and contract execution without embedding domain rules in the application service.

### Infrastructure Layer

`internal/infrastructure/persistence/mdbxstore`

This layer provides MDBX-backed persistence for the `Chain` aggregate. It stays outside the domain so that persistence does not leak storage concerns into protocol behavior.

### Delivery Layer

`cmd/gressus`

The CLI is currently the primary adapter. It opens a repository when possible, loads or builds the demo chain, validates it, and prints the resulting chain as JSON.

## Ledger Model

### Addresses And Assets

The current prototype uses normalized string addresses and uppercase asset symbols. This is intentionally simple in Phase 0. The roadmap already calls out richer address and identity modeling as a next step.

### Transactions

The transaction model is explicit and typed. The current implementation supports the following transaction types:

| Transaction type | Purpose |
| --- | --- |
| `transfer` | Move an asset balance between addresses |
| `mint` | Create asset balance |
| `burn` | Destroy asset balance |
| `contract_deploy` | Deploy a contract instance from an approved template |
| `contract_call` | Execute a method on an existing contract |
| `audit_validator_register` | Register an audit validator by staking GRS and providing metadata |
| `contract_audit_request` | Open an audit request for a template hash and policy version |
| `contract_audit_attestation` | Record an audit validator's approval or rejection |
| `contract_audit_challenge` | Challenge a previously approved template |
| `contract_audit_challenge_attestation` | Record challenge approval or rejection |

Transaction IDs are derived from the transaction payload, not from mutable metadata. In the current implementation this is done by hashing a normalized JSON payload. The roadmap includes turning canonical serialization into a stable public contract.

### Blocks

Each block includes:

- `index`
- `timestamp`
- ordered `transactions`
- `state_root`
- `merkle_root`
- `previous_hash`
- `nonce`
- `hash`

The current bootstrap consensus rule is simple proof-of-work: the block hash must begin with a number of leading zero hexadecimal characters equal to the configured difficulty. This provides an integrity gate for the prototype, but it is not yet a full network consensus system.

### Chain

The `Chain` aggregate is responsible for:

- creating the genesis block
- mining new blocks
- validating the full chain
- replaying state transitions
- resolving balances, contracts, validators, audit requests, approvals, and challenges from the committed state

## Deterministic State Model

One of the most important properties in Gressus is that execution is state-root committed.

The internal state snapshot tracks:

- balances
- deployed contracts
- registered audit validators
- audit requests
- audit challenges
- approved templates

After applying a block's transactions, the system serializes a canonical view of that state and hashes it into a `state_root`. During validation, the chain is replayed block by block and each `state_root` is recomputed. If any transaction payload, state transition, or contract outcome differs, validation fails.

Conceptually:

- `tx_id = sha256(normalized_transaction_payload)`
- `merkle_root = Merkle(tx_id...)`
- `state_root = sha256(normalized_state_snapshot)`
- `block_hash = sha256(normalized_block_payload)`

In the current implementation, these normalized payloads are encoded as structured JSON with deterministic sorting rules where necessary, such as contract parameters, contract state, approver lists, and stored state records.

## Smart Contract Model

### Why Template-Based Contracts

Gressus does not currently execute arbitrary bytecode or general scripting languages. Instead, it routes contract deployment and execution through built-in template handlers. This has several advantages:

- execution logic is explicit and reviewable
- replay remains deterministic
- validation cost is easier to reason about
- publication can be gated by auditing a concrete template hash

This is a deliberate safety choice, not a temporary omission.

### Contract Data Model

A deployed contract stores:

- contract ID
- template name
- template hash
- owner
- asset symbol
- current balance
- contract state entries
- creation timestamp

### Deployment Rules

To deploy a contract:

- the deployer must reference a valid contract ID
- the template name must be valid
- the template hash must be a 64-character digest
- the template hash must already be audit-approved and not revoked
- any initial funding amount is debited from the deployer and credited to the contract balance

### Calls

To call a contract:

- the caller references an existing contract ID
- the method name must be valid
- the call amount must be zero
- the asset must match the contract's asset

Contract methods update contract state and may transfer the contract's own balance according to the template rules.

### Built-In `escrow` Template

The first built-in contract template is `escrow`.

Deployment parameters:

- `beneficiary` is required
- `arbiter` is optional

Stored state:

- `beneficiary`
- `arbiter` if present
- `status`, initially `open`

Supported methods:

- `release`
- `refund`

Authorization model:

- the contract owner may act
- the optional arbiter may also act

Behavior:

- `release` transfers the full contract balance to the beneficiary and marks the contract as `released`
- `refund` transfers the full contract balance back to the owner and marks the contract as `refunded`

This template demonstrates the intended contract philosophy: narrow, deterministic, and auditable.

## On-Chain Audit Layer

The audit layer is one of the defining features of Gressus. It turns contract publication into a first-class on-chain workflow instead of assuming that code review happens off to the side.

### Audit Validator Registration

An audit validator must submit an `audit_validator_register` transaction that:

- stakes at least `10,000 GRS`
- supplies an `https://` domain
- includes a KYC proof with:
  - provider
  - subject hash
  - credential hash
  - expiration timestamp

The chain enforces several constraints:

- the validator must have enough GRS to lock the stake
- the KYC proof must not be expired at registration time
- the KYC subject hash must be unique
- the KYC credential hash must be unique
- the public domain must be unique

Importantly, the chain stores only hashed KYC references and metadata, not raw personal identity data.

### Audit Requests

To request publication approval for a contract template, a requester submits `contract_audit_request` with:

- template name
- template hash
- policy version
- fee in GRS

Current protocol constants:

| Parameter | Current rule |
| --- | --- |
| Required audit approvals | 10 |
| Minimum validator stake | 10,000 GRS |
| Minimum audit fee | 10 GRS |
| Bootstrap demo audit fee | 1,000 GRS |

The fee is debited when the request is opened. The request remains pending until it either collects enough approvals or can no longer mathematically succeed.

### Audit Attestations

Registered validators may submit `contract_audit_attestation` transactions.

Each attestation includes:

- the request ID
- `approved = true` or `false`
- a report hash

Rules enforced by the chain:

- the validator must be registered
- the validator stake must still meet the minimum
- the validator KYC record must still be valid at attestation time
- a validator may attest only once per request
- the request must still be pending

### Approval Rule And Quorum Reachability

A template becomes approved only after `10` positive attestations for the same template hash.

The request is rejected only when the remaining eligible validators can no longer produce the required total approvals. In other words, the protocol does not reject merely because a negative attestation exists; it rejects when success becomes unreachable.

This nuance matters:

- with exactly 10 eligible validators, a single rejection makes approval impossible
- with more than 10 eligible validators, a request may remain pending even after some rejections

### Audit Rewards

Audit fees are paid out incrementally to validators who attest.

Current reward rule:

- reward per attestation = `request_fee / 10`

In the bootstrap demo, the audit fee is `1,000 GRS`, so each of the 10 approving validators receives `100 GRS`.

### Approved Template Record

When approval succeeds, the state stores:

- template name
- template hash
- policy version
- originating request ID
- approval timestamp
- sorted list of approving validator addresses
- revocation status fields

Contract deployment checks this approval state before allowing publication.

## Challenge, Revocation, And Slashing

Approval is not final forever. Gressus allows previously approved templates to be challenged on-chain.

### Opening A Challenge

A `contract_audit_challenge` transaction includes:

- template name
- template hash
- evidence hash
- challenge fee

Current protocol constants:

| Parameter | Current rule |
| --- | --- |
| Required challenge approvals | 10 |
| Minimum challenge fee | 10 GRS |
| Bootstrap demo challenge fee | 1,000 GRS |
| Slash amount per approving validator | 1,000 GRS |

Only one pending challenge may exist at a time for a given approved template hash.

### Challenge Attestations

Validators submit `contract_audit_challenge_attestation` with:

- challenge ID
- approval or rejection
- report hash

Eligibility rules mirror audit attestations:

- validator must be registered
- stake must meet the minimum
- KYC must still be valid
- one attestation per validator per challenge

### Sustained Challenge Outcome

If a challenge gathers `10` positive challenge attestations:

- the original approval is marked as revoked
- the revocation is linked to the challenge ID
- each original approving validator is slashed by up to `1,000 GRS`
- the challenger receives the total slashed collateral

Challenge attesters are also paid from the challenge fee using the same `fee / 10` reward pattern.

### Rejected Challenge Outcome

As with audit requests, a challenge remains pending while success is still mathematically reachable. It becomes rejected only when the remaining eligible validator set can no longer produce the required approvals.

### Scope Of Revocation

Revocation prevents new deployments that rely on the revoked template approval.

The current implementation does **not** automatically unwind, freeze, or destroy contracts that were already deployed before the revocation. That is an intentional and important limitation to understand at the current stage.

## Asset And Economic Model

The ledger currently uses `GRS` as the protocol asset for the bootstrap flow.

### Current Economic Roles Of GRS

`GRS` is used for:

- account balances
- validator staking collateral
- audit-request fees
- challenge fees
- validator reward payouts
- contract funding
- slashing transfers to challengers

### What Is Not Final Yet

The current repository does **not** yet define a finished monetary policy such as:

- fixed maximum supply
- emission schedule
- staking yield schedule
- governance-controlled issuance policy
- fee burn policy

`mint` and `burn` exist as protocol transaction types, but the policy layer around who may mint, under what authority, and under what issuance rules is not yet formalized in the current codebase. In practice, genesis minting is used to bootstrap balances in tests and the demo flow.

## Persistence And Node Operation

### CLI Runtime

Running `go run ./cmd/gressus` executes the bootstrap application flow and prints the resulting validated chain as JSON.

### Repository Abstraction

The application depends on a `ChainRepository` interface with `Load` and `Save`, keeping persistence behind a domain boundary.

### MDBX Storage

When CGO and a compatible native compiler are available, Gressus uses MDBX persistence. The MDBX adapter:

- stores chain metadata separately from blocks
- indexes blocks by height
- maintains a block-hash to height index
- validates the chain before saving
- writes updates transactionally

This gives the project a realistic persistence path without coupling protocol logic to the storage engine.

### Portable Mode

When MDBX is unavailable, the application falls back to portable execution without native persistence. This keeps the demo and tests usable across environments while the storage layer matures.

### Platform Coverage

The repository already includes Linux and Windows MDBX workflows, plus portable no-CGO paths, to reduce the risk of platform-specific drift.

## Security Model

### Current Security Properties

The implemented prototype already enforces several important safety properties:

- amounts are modeled as unsigned integers, not floating point numbers
- transaction IDs are derived from normalized payloads
- blocks are hash-linked
- Merkle roots commit the ordered transaction set
- state roots commit the deterministic post-execution state
- chain validation replays execution from genesis
- contract execution is deterministic and template-based
- audited publication is bound to a concrete template hash
- validators must stake collateral before participating
- validator uniqueness is checked through domain and KYC hash constraints
- raw KYC identity data is not stored on-chain
- unsafe approved templates can later be revoked and the approvers slashed

### Current Limitations And Open Risks

The system is still a prototype and intentionally incomplete. The most important current limitations are:

- no Ed25519 signatures yet
- no account nonces or replay protection yet
- addresses are still normalized strings rather than richer identity objects
- canonical serialization is deterministic in practice but not yet formalized as a public protocol contract
- there is no mempool yet
- there is no RPC API yet
- there is no peer-to-peer networking yet
- there is no finalized consensus interface, validator lifecycle, or fork-choice logic yet
- current proof-of-work usage is a local integrity mechanism, not a production network consensus design
- already deployed contracts are not automatically remediated after approval revocation
- trust in the off-chain KYC provider and audit-report production process remains external to the chain

These are not hidden assumptions; they are the explicit focus of upcoming roadmap phases.

## Bootstrap Demo Flow

The current application service demonstrates the entire ledger lifecycle in a compact six-block scenario:

1. Genesis block mints GRS to the treasury and to 10 future audit validators.
2. A second block registers the 10 audit validators, each staking `10,000 GRS`.
3. A third block includes a regular transfer plus an audit request for the `escrow` template hash.
4. A fourth block records 10 positive audit attestations, approving the template.
5. A fifth block deploys `demo-escrow` funded with `2,500 GRS`.
6. A sixth block calls `release`, sending the escrowed balance to `merchant-1`.

This is important because Gressus is not just a diagram or roadmap document. The repository already contains an executable, test-backed reference flow that exercises the design from genesis through audited contract execution.

## Roadmap

The roadmap is organized into four forward phases after the current bootstrap milestone.

### Phase 0: Functional Bootstrap

Implemented today:

- DDD-oriented ledger bounded context
- application bootstrap service
- CLI adapter
- chain validation and tamper-detection tests
- deterministic Merkle and state-root flow
- contract deployment and execution
- on-chain audit approval
- challenge, revocation, and slashing
- MDBX repository adapter
- CI scaffolding with formatting, vetting, vulnerability, and platform checks

### Phase 1: Cryptographic Integrity

Planned next:

- Ed25519 wallet keys and signed transactions
- replay protection via account nonces
- canonical serialization as a stable public contract
- fuzz testing for transaction and block validation
- richer address value objects

### Phase 2: Node Foundations

Planned:

- repository interfaces for broader chain persistence
- persistent storage for blocks and chain metadata as a more general node capability
- mempool validation and deterministic ordering
- RPC read endpoints for blocks, transactions, and chain state
- integration tests that launch a local node process

### Phase 3: Consensus And Networking

Planned:

- explicit consensus interface
- validator lifecycle model
- peer discovery and gossip
- fork-choice and finality strategy
- adversarial tests for malformed peers and invalid blocks

### Phase 4: Release Maturity

Planned:

- protected `main` and `develop` branches with required checks
- signed release tags
- published checksums and SBOM artifacts
- deployment environments for staging and production

## Strategic Positioning

Gressus is best understood as a high-assurance contract-publication ledger prototype rather than a general-purpose chain.

Its differentiators today are:

- deterministic state-root committed execution
- template-based contracts instead of open-ended VM logic
- an on-chain publication workflow tied to template hashes
- post-approval revocation and slashing for failed audits
- a codebase already organized to evolve into a fuller node architecture

This makes Gressus particularly interesting for domains where contract safety, audit traceability, and deterministic replay matter more than unrestricted programmability.

## Conclusion

Gressus already demonstrates a coherent protocol thesis in code:

- a blockchain should commit both data and executed state
- contract publication should be governed, auditable, and challengeable
- deterministic templates can reduce consensus risk
- security-sensitive behavior belongs in the domain model, not in informal process

The current system is still a prototype, and the roadmap openly acknowledges the missing cryptographic, networking, and release-maturity pieces. But the foundation is real: the ledger runs, validates, persists, executes contracts, pays audit participants, and revokes unsafe template approvals through on-chain state transitions.

That combination of implemented determinism and clearly staged evolution is the core of Gressus.
