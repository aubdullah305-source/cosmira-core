# COSMIRA native chain — engineering prototype

This is a new chain implementation written in Go's standard library. It does **not** use Bitcoin Core, Bitcoin consensus code, or a Bitcoin fork.

## Included in this first milestone
- Deterministic COSMIRA genesis block (no premine or allocations).
- SHA-256 proof-of-work block hashing.
- Fixed prototype difficulty (12 leading zero bits).
- Previous-block linkage, sequential heights, monotonic timestamps, payload size limits.
- Full-chain validation and tamper-rejection tests.
- Local JSON persistence with restrictive file permissions.

## Run
Requires Go 1.22+.

```sh
cd native
go test ./...
go run ./cmd/cosmira-node -action init
go run ./cmd/cosmira-node -action mine -data "first local prototype block"
go run ./cmd/cosmira-node -action status
```

## Critical scope limits
This is a **single-machine consensus prototype**, not a production cryptocurrency or public network. It currently has no peer-to-peer networking, transaction format, signature validation, UTXO/account state, wallet, issuance, fee market, difficulty retargeting, anti-spam rules, database recovery, RPC server, or independent security audit. The 1,000,000,000 CMR maximum and six decimals are project parameters but are **not yet enforced as monetary consensus rules**, because balances and issuance do not exist in this milestone.

No coin is premined or allocated. No mainnet launch is authorized by this code. Next milestones: signed transactions and deterministic state machine; explicit supply/issuance and genesis allocation policy; P2P peer protocol; difficulty adjustment and chain selection; persistent database; wallet; adversarial testing and independent audit.
