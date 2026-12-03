# COSMIRA Wallet ↔ Node API contract

**Status: integration contract only. No live COSMIRA node or API gateway is deployed.**

## Architecture

Android browser/PWA → HTTPS read-only API gateway → private COSMIRA node JSON-RPC.

Do not expose node RPC directly to the public internet. Do not put RPC credentials, wallet seed phrases, private keys, or signing keys in frontend code. The gateway must allowlist methods and enforce rate limits, request validation, TLS, origin policy, and monitoring. Bitcoin Core documents its JSON-RPC interface and explicitly warns against exposing RPC to arbitrary internet traffic: https://github.com/bitcoin/bitcoin/blob/master/doc/JSON-RPC-interface.md

## Configure the frontend

Set the `cosmira-api-base` meta tag in `app/index.html` to the gateway's HTTPS base URL only after the gateway is deployed. Leave it blank while no gateway exists. The frontend fails closed when unset.

## Required read-only endpoints

### GET /v1/status

Example response:
```json
{
  "chain": "cosmira",
  "ticker": "CMR",
  "max_supply": "1000000000",
  "blocks": 0,
  "best_block_hash": "64-character-hex-block-hash",
  "connections": 0,
  "synced": false
}
```

The client verifies chain identity, ticker, the user's 1 billion CMR supply decision, block height, and block hash before showing a connected state. The example is a schema only, not live data.

### GET /v1/address/{address}/balance

Example response:
```json
{ "confirmed": "0.000000", "ticker": "CMR" }
```

The gateway must derive this from the actual COSMIRA chain and validate the address against COSMIRA's final address encoding. Do not return a hard-coded or simulated balance.

## Not included yet

- No endpoint URL or server exists.
- No live node exists.
- No key generation, seed phrase, signing, send, receive, or transaction broadcast.
- No balance or transaction history may be represented as live until verified against the actual chain.
- Write endpoints must be designed separately after the node, wallet model, and key custody approach are implemented and audited.
