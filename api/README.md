# COSMIRA read-only gateway

This is an initial backend scaffold. It is deliberately read-only and fails closed.

## Requirements
- Node.js 20 or later.
- A COSMIRA node running locally with RPC bound only to loopback.
- Node RPC cookie authentication enabled.
- A verified COSMIRA genesis hash.
- HTTPS reverse proxy and exact wallet origin configured before remote access.

## Start locally
1. Copy `.env.example` to `.env` and set the absolute cookie path.
2. Do not invent `COSMIRA_EXPECTED_GENESIS`. Keep it blank until the real genesis is independently verified.
3. Set `COSMIRA_ALLOWED_ORIGIN` to the exact wallet origin if browser requests come from another origin.
4. Run `npm run check`, then `npm start`.

The server reads environment variables directly; load them using your deployment's secret/environment manager. Do not commit `.env`, RPC cookies, or passwords.

## Routes
- `GET /health`: process health only; does not prove a chain is online.
- `GET /v1/status`: queries local node RPC for blockchain info, network info, and genesis hash. Returns a COSMIRA identity only if genesis hash exactly matches the configured verified value.
- `GET /v1/address/{address}/balance`: returns HTTP 501 until a correct chain indexer and address validation exist. It never invents balances.

## Security boundary
- Node RPC URL is restricted to loopback.
- Authentication uses the node's cookie file and is never sent to the browser.
- Only fixed read-only RPC methods are called.
- CORS allows one exact origin only.
- Rate limiting, request timeouts, no-store responses, and generic error messages are enabled.
- This is not yet production-hardened. Add TLS termination, firewalling, process supervision, structured monitoring, stronger distributed rate limiting, and independent security review before internet exposure.
- No wallet keys, signing, sends, or broadcasts are implemented.
- The 1,000,000,000 CMR value is a project configuration assertion, not proof of consensus enforcement. The node must enforce and test the cap independently.

## Current blocker
There is no completed COSMIRA node, no verified genesis hash, and no address indexer. Therefore the gateway cannot report a live COSMIRA connection yet.
