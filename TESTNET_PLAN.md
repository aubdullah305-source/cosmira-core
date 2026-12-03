# COSMIRA CMR Testnet Foundation Plan

**Status:** Draft — planning only  
**Network:** Private/local development testnet  
**Ticker:** CMR (working symbol)  
**Repository:** cosmira-core

## 1. Purpose

Build a safe, non-public prototype to test the proposed COSMIRA blockchain design. Testnet coins must have no monetary value and must not be sold, marketed as investments, or represented as redeemable.

This document is not a mainnet launch authorization, a legal opinion, or confirmation that cryptocurrency issuance or use is permitted in Bangladesh.

## 2. Proposed technical direction

The project is exploring a Bitcoin Core-derived implementation with:
- C++ codebase, subject to a source-code and license review before choosing a fork base.
- UTXO transaction model.
- Proof-of-Work consensus for experimentation only.
- Deterministic chain parameters and genesis-block construction.
- Wallet, node, RPC, and transaction tests.

No consensus parameters are final. Network magic, ports, address prefixes, proof-of-work limit, block timing, difficulty adjustment, and genesis data must be selected and tested before implementation.

## 3. Testnet phases

### Phase A — Repository and design review
- Inventory the current repository and confirm its license and source contents.
- Record the exact upstream Bitcoin Core version or commit if a fork is selected.
- Write and review monetary, consensus, governance, and genesis-allocation specifications.
- Keep all proposed supply and allocation figures clearly marked as unapproved.

### Phase B — Local development network
- Build a node from a pinned source revision.
- Run at least two local nodes.
- Verify peer connection, block creation, synchronization, and restart behavior.
- Use test-only coins with no real-world value.

### Phase C — Transaction and wallet testing
- Create test wallets and addresses.
- Send test transactions between nodes.
- Test confirmations, fees, invalid transactions, and wallet recovery.
- Add automated tests for monetary limits and all amount conversions.

### Phase D — Security and review
- Test malformed messages, invalid blocks, chain reorganizations, and denial-of-service limits.
- Review consensus-critical code independently.
- Do not expose an internet-facing public testnet until the design and security review justify it.

## 4. Monetary design questions that must be resolved

The current proposal is 1,000,000,000,000 CMR with 6 decimal places. This is a proposal, not an approved monetary policy.

Before implementation, verify every amount representation and arithmetic operation across consensus, wallet, RPC, fees, serialization, and tests. Six decimal places gives 10^18 base units at the proposed maximum supply, which fits a signed 64-bit integer, but this alone does not prove the implementation safe.

The proposed genesis allocations are not final. Do not hardcode recipients, private keys, or allocation addresses without a separately reviewed and explicitly approved allocation specification.

## 5. Proof-of-Work security warning

The current idea of having no block subsidy and relying only on transaction fees creates a serious bootstrapping and miner-incentive challenge, especially when transaction demand is low. A testnet can explore this behavior, but it cannot prove that a real-value network would be secure. No mainnet decision should be made until this issue has a credible, independently reviewed solution.

## 6. Governance principles

Consensus rules are enforced by validating nodes. Miners propose blocks; users and node operators choose which software to run. Community polls may advise maintainers but do not automatically change consensus rules. Any future rule change needs a documented proposal, implementation, testing, review, and an explicit activation process.

## 7. Legal and operational boundary

Before any real-money activity, obtain qualified Bangladesh legal and regulatory advice. Do not offer banking, custody, exchange, payment, or investment services based on this prototype without confirming all applicable permissions.

## 8. Immediate next actions

1. Inspect the repository and decide whether it is empty documentation scaffolding or contains a usable source tree.
2. Select and pin an upstream source revision only after license and compatibility review.
3. Draft exact testnet-only consensus parameters.
4. Implement a local-only build and two-node test.
5. Add automated tests before considering any public testnet.

**Current milestone:** planning document only. No coin, blockchain network, genesis block, wallet, or token allocation has been created.
