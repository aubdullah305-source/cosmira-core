# COSMIRA Consensus Design

**Status: Preliminary design — not implemented, audited, or activated.**

## Proposed direction

- Codebase: Bitcoin Core fork, subject to license and upstream review.
- Implementation language: C++.
- Ledger model: UTXO.
- Consensus family: Proof of Work.
- Monetary policy: proposed fixed genesis allocation, no later issuance, and no block subsidy.
- Network status: development/testnet only until security and legal reviews are complete.

## Rules that must be specified before implementation

1. Network magic, message start, ports, address prefixes, and chain identifiers.
2. Genesis block header, timestamp, nonce, difficulty target, and deterministic initial UTXO allocation.
3. Proof-of-work algorithm, target spacing, retarget rules, minimum difficulty policy, and chain selection.
4. Block size/weight and transaction policy limits.
5. Transaction format, signatures, script rules, locktime, and sequence behavior.
6. Fee calculation, minimum relay policy, and miner fee incentives.
7. Subsidy and issuance validation, including explicit rejection of any post-genesis creation.
8. Replay protection and separation from Bitcoin and other networks.
9. Upgrade and activation mechanisms.
10. Test vectors, functional tests, fuzzing, and adversarial network tests.

## Genesis allocation requirements

Bitcoin's original genesis coinbase output is specially handled and is not an ordinary spendable UTXO. A COSMIRA allocation must therefore use a carefully designed deterministic initialization mechanism. Every validating node must independently derive the same initial state from consensus parameters.

Before activation, tests must prove:
- The initial allocation is deterministic across platforms and builds.
- The sum of all allocations equals the declared maximum supply exactly.
- No allocation can be duplicated or created by alternate serialization.
- No further coin creation is possible through blocks, transactions, reorgs, or edge cases.
- Initial outputs follow clearly specified spendability and lock/vesting rules.
- Invalid genesis parameters cause startup or consensus validation failure.

Do not insert recipient addresses or allocation outputs until the allocation schedule is explicitly approved and independently reviewed.

## Fee-only proof-of-work risk

With no block subsidy, miners depend entirely on transaction fees. A low-usage chain may have insufficient hash power and become vulnerable to attacks or unstable block production. The design must evaluate security budgets, hash-rate concentration, fee volatility, mining incentives, and fallback risks before any public launch.

## Development policy

Do not copy Bitcoin network parameters blindly. Inspect the exact upstream version being forked and review all monetary arithmetic, serialization, wallet, RPC, networking, validation, and test code. Every consensus change requires regression tests and independent review.

No mainnet launch is authorized by this document.
