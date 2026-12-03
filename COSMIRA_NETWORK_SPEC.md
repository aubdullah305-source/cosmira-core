# COSMIRA Network Parameters — Testnet Proposal

**Status: Draft engineering proposal. Not implemented, activated, audited, or approved for mainnet.**

This document turns the current COSMIRA direction into a reviewable first network-parameter plan. It is deliberately testnet-only. Values below are candidates for implementation after they are checked against the exact Bitcoin Core v31.3 source and covered by tests.

## 1. Project identity

- Network name: COSMIRA
- Asset name: COSMIRA
- Proposed ticker: CMR (working symbol; not a legal or exchange designation)
- Codebase direction: Bitcoin Core v31.3 fork
- Ledger: UTXO
- Consensus family: Proof of Work
- Initial deployment: isolated private/regtest-style development network only

## 2. Candidate test-network separation

| Parameter | Candidate | Notes |
|---|---|---|
| Human-readable network label | `cosmira-test` | Must never be confused with mainnet |
| P2P port | `29444` | Candidate only; check for conflicts before use |
| RPC port | `29443` | Bind to localhost in development |
| Address prefix | Not assigned | Select only after checking all supported encodings |
| Bech32 HRP | `cmrt` | Candidate only; verify no collision |
| Message-start bytes | Not assigned | Generate and test a unique four-byte value; do not reuse Bitcoin values |
| DNS/fixed seeds | None | Private test network starts from explicit node addresses |
| Public discovery | Disabled | No public seed infrastructure in this phase |

Do not copy these candidate values into consensus code without confirming the exact v31.3 chain-parameter interfaces and writing collision/separation tests.

## 3. Consensus decisions still open

The following must be selected explicitly and tested before a COSMIRA node can validate blocks:

1. Proof-of-work hash algorithm and proof-of-work limit.
2. Target block interval and difficulty adjustment algorithm.
3. Test-network minimum-difficulty behavior and any difficulty-reset rules.
4. Block weight/size limits and transaction policy.
5. Subsidy schedule and whether any post-genesis issuance is permitted.
6. Fee policy and miner incentive model.
7. Activation/versioning rules for future consensus upgrades.
8. Genesis block header and initial chain state.

The current monetary-policy draft proposes no block subsidy and fee-only miner compensation. This is a serious launch-security risk. This proposal does not resolve or approve that policy.

## 4. Monetary values — not yet implemented

Current draft proposal only:

- Maximum supply: 1,000,000,000,000 CMR.
- Decimal places: 6.
- Maximum smallest units: 1,000,000,000,000,000,000 (10^18).
- Proposed issuance: one-time genesis allocation.
- Proposed later issuance: none.

Before implementation, audit every monetary path: consensus validation, amount range checks, transaction serialization, fees, wallet, RPC, database, mining, and tests. A single constant change is not sufficient.

## 5. Genesis and allocations

No genesis timestamp, nonce, merkle root, recipient address, or spendable allocation output is approved.

Bitcoin's genesis coinbase output is specially handled. COSMIRA must use a deterministic, consensus-validated initial-state mechanism and prove that every node derives exactly the same state. The total must equal the approved supply, with no duplicates or later creation path.

The allocation percentages in `GENESIS_ALLOCATION.md` remain unapproved discussion figures. Do not encode them into source code.

## 6. Required implementation sequence

1. Build and test upstream Bitcoin Core v31.3 unchanged.
2. Add COSMIRA test-network identifiers and ports in a separate patch.
3. Add chain-identity tests proving separation from Bitcoin mainnet, testnet, signet, and regtest.
4. Create a private multi-node test network; test peer discovery, block relay, transactions, restart, and reorganization behavior.
5. Implement and test the selected consensus and monetary rules only after design review.
6. Implement deterministic genesis state only after allocation approval.
7. Run fuzzing, adversarial tests, reproducible builds, and independent security review.

## 7. Safety and launch boundary

This file does not create a coin, genesis block, wallet, or working network. It does not authorize a public launch, token sale, deposits, exchange listing, custody, or payment/banking operations. Keep all development test-only. Obtain qualified Bangladesh legal/regulatory advice before any real-value activity.

## 8. Approval record

No candidate parameter in this document is final. Record each decision in a versioned proposal with rationale, compatibility impact, tests, and explicit approval before activation.
