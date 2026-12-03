# COSMIRA upstream source baseline

**Status:** Engineering baseline selection — not a production release.

## Selected upstream tag

- Project: Bitcoin Core
- Repository: https://github.com/bitcoin/bitcoin
- Pinned tag: `v31.3`
- Rationale: use a specific tagged release rather than tracking a moving branch.

The tag must be independently verified against Bitcoin Core's published release-signing process before any production use. A tag name alone is not proof of authenticity.

## Fetch the source

From a Linux development environment with Git installed:

```bash
bash scripts/bootstrap-bitcoin-core.sh
```

The script fetches the pinned source into `vendor/bitcoin-core`. It refuses to overwrite an existing directory.

## What this does not do

This step only fetches upstream source. It does not:
- create a CMR coin or a COSMIRA blockchain;
- alter Bitcoin consensus rules or monetary units;
- define COSMIRA network identifiers, genesis data, or addresses;
- implement the proposed 1 trillion CMR supply;
- create spendable genesis allocations;
- prove that a node builds or passes tests.

## Required engineering work after source acquisition

1. Record and verify the exact upstream commit and release signatures.
2. Review upstream licensing and preserve required notices.
3. Build upstream unchanged and run its test suite as a baseline.
4. Design a separate COSMIRA chain-parameter and consensus patch.
5. Add monetary-unit and supply invariants with exhaustive tests.
6. Implement and test deterministic genesis initialization and spendable allocation outputs.
7. Run multiple isolated nodes and test block propagation, transactions, restarts, and reorganizations.
8. Obtain independent security review before considering a public network.

## Critical open design issue

A Proof-of-Work chain with no block subsidy and fees as the only miner reward may not attract enough hash power to resist attacks, particularly at launch. This must be resolved before any real-value network is considered.

## Safety and legal boundary

Keep development isolated and use test-only coins. Do not solicit deposits, sell tokens, promise returns, or represent CMR as legal tender. Obtain qualified Bangladesh legal and regulatory advice before any real-money payment, exchange, custody, banking, or issuance activity.
