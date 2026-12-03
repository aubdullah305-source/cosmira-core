# COSMIRA Mainnet Engineering Status

**Current release status: NOT BUILT — NOT SAFE TO LAUNCH.**

This repository is being developed toward a real COSMIRA main network. A test-only prototype is not the final objective. However, calling a network "mainnet" or assigning ports does not make it a real, secure blockchain.

## Work completed in this engineering branch

- Selected Bitcoin Core v31.3 as the upstream codebase baseline.
- Added a bootstrap script that fetches the pinned upstream tag.
- Added a baseline build workflow file.
- Added a preliminary COSMIRA network specification.
- Inspected upstream v31.3 chain-parameter source files to map where network identity and consensus parameters are configured.
- Opened GitHub issue #1 to track the mainnet implementation and acceptance criteria.
- Updated the monetary documentation to reflect the project owner's 1 billion CMR maximum-supply decision.

## What is not complete

- The upstream source has not yet been imported into this repository by the bootstrap workflow.
- The workflow has not yet produced a successful build/test result.
- No `cosmira` chain type is implemented in C++.
- No COSMIRA mainnet genesis block or verified proof-of-work nonce exists.
- No unique mainnet network identifiers have been integrated into a node.
- No CMR amount/supply rules have been integrated into consensus, wallet, RPC, and storage code.
- No deterministic, spendable genesis allocation is implemented.
- No mining incentive model has passed security/economic review.
- No mainnet binaries or independent node interoperability results exist.

## Current monetary direction

The project owner's selected maximum supply is **1,000,000,000 CMR (1 billion)** with six decimal places, corresponding to 10^15 smallest units. This replaces the previous 1 trillion proposal. It is documented but not yet implemented in consensus code.

The proposed no-block-subsidy, fee-only mining model is a serious security risk and remains unresolved. The proposed allocation percentages are not approved and must not be encoded as spendable outputs.

## Why source changes must be staged

Bitcoin Core v31.3 separates chain selection, chain parameters, RPC base parameters, proof-of-work settings, genesis construction, and monetary validation. A safe fork must change and test all affected paths. Editing a label or a maximum-money constant is not enough.

## Mainnet release gates

1. Verify upstream release provenance and preserve license notices.
2. Import and build the complete pinned upstream source unchanged.
3. Implement a distinct `-chain=cosmira` network identity.
4. Implement unique network magic, ports, data directory, address encodings, and peer isolation.
5. Specify and implement proof-of-work and difficulty rules.
6. Specify and implement CMR monetary invariants across all code paths.
7. Generate and independently verify the genesis block and initial state.
8. Run automated unit, functional, fuzz, multi-node, reorganization, and adversarial tests.
9. Obtain independent security review and qualified Bangladesh legal/regulatory review before any real-value operation.

## Operating rule

Do not publish a purported mainnet binary, solicit deposits, sell CMR, promise returns, or operate custody/payment/banking services while these gates are open. Keep all development isolated until the network is independently validated.
