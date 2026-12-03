# COSMIRA transaction and balance engine — prototype milestone 2

This package adds an account-state prototype to the independent COSMIRA chain.

## Monetary units
- 1 CMR = 1,000,000 base units (6 decimals).
- Maximum supply: 1,000,000,000 CMR = 1,000,000,000,000,000 base units.
- Genesis allocations are explicit input to `NewState`; no premine or recipient is configured by default.
- Genesis allocation totals are checked against the cap.
- The ledger verifies that the sum of balances equals recorded supply.

## Transactions
- Ed25519 public-key signatures.
- Address = first 20 bytes of SHA-256(public key), hex encoded.
- Signed fields: domain separator, public key, recipient, nonce, amount, fee.
- Per-account sequential nonces prevent simple replay.
- Amounts and fees use integer base units only.
- Fees are burned in this prototype; no miner reward or fee payout is implemented.
- State updates occur only after signature, nonce, funds, overflow, and supply checks.

## Tests
```sh
cd native
go test ./...
```

## Critical limitations
This ledger is not yet connected to block validation or the node CLI. There is no transaction mempool, block transaction commitment, P2P propagation, key storage, wallet integration, account recovery, validator/miner fee payout, difficulty retargeting, or production database. Genesis allocation values and recipients remain unapproved. No real CMR exists and this is not safe for real funds. The chain must deterministically replay and validate all transactions as part of block consensus before this can be considered a network.
