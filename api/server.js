import http from "node:http";
import fs from "node:fs/promises";
import process from "node:process";

const PORT = Number(process.env.API_PORT || 8787);
const HOST = process.env.API_HOST || "127.0.0.1";
const RPC_URL = process.env.COSMIRA_RPC_URL || "http://127.0.0.1:29443/";
const RPC_COOKIE_FILE = process.env.COSMIRA_RPC_COOKIE_FILE || "";
const EXPECTED_GENESIS = (process.env.COSMIRA_EXPECTED_GENESIS || "").toLowerCase();
const ALLOWED_ORIGIN = process.env.COSMIRA_ALLOWED_ORIGIN || "";
const MAX_SUPPLY = "1000000000"; // project decision; node consensus implementation must independently enforce it
const WINDOW_MS = 60_000;
const MAX_REQUESTS = 60;
const buckets = new Map();

if (!Number.isInteger(PORT) || PORT < 1 || PORT > 65535) throw new Error("Invalid API_PORT.");
const rpcUrl = new URL(RPC_URL);
if (rpcUrl.protocol !== "http:" || !["127.0.0.1", "::1", "localhost"].includes(rpcUrl.hostname)) {
  throw new Error("COSMIRA_RPC_URL must point to a local node RPC listener. Never expose node RPC publicly.");
}

function send(res, status, body, extra = {}) {
  const payload = JSON.stringify(body);
  res.writeHead(status, {
    "Content-Type": "application/json; charset=utf-8",
    "Cache-Control": "no-store",
    "X-Content-Type-Options": "nosniff",
    "Content-Length": Buffer.byteLength(payload),
    ...extra
  });
  res.end(payload);
}

function cors(req, res) {
  const origin = req.headers.origin;
  if (!origin) return true;
  if (!ALLOWED_ORIGIN || origin !== ALLOWED_ORIGIN) return false;
  res.setHeader("Access-Control-Allow-Origin", ALLOWED_ORIGIN);
  res.setHeader("Vary", "Origin");
  res.setHeader("Access-Control-Allow-Methods", "GET, OPTIONS");
  res.setHeader("Access-Control-Allow-Headers", "Accept");
  return true;
}

function rateAllowed(req) {
  const key = req.socket.remoteAddress || "unknown";
  const now = Date.now();
  const old = buckets.get(key);
  if (!old || now - old.start >= WINDOW_MS) {
    buckets.set(key, { start: now, count: 1 });
    return true;
  }
  old.count += 1;
  return old.count <= MAX_REQUESTS;
}

async function rpc(method, params = []) {
  if (!RPC_COOKIE_FILE) throw new Error("Node RPC cookie file is not configured.");
  const cookie = (await fs.readFile(RPC_COOKIE_FILE, "utf8")).trim();
  if (!cookie.startsWith("__cookie__:") || cookie.length < 20) throw new Error("Invalid node RPC cookie.");
  const response = await fetch(rpcUrl, {
    method: "POST",
    headers: {
      "Authorization": "Basic " + Buffer.from(cookie).toString("base64"),
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ jsonrpc: "2.0", id: "cmr-api", method, params }),
    signal: AbortSignal.timeout(5000),
    redirect: "error"
  });
  if (!response.ok) throw new Error("Node RPC unavailable.");
  const data = await response.json();
  if (data.error) throw new Error("Node RPC rejected the request.");
  return data.result;
}

async function status() {
  if (!/^[0-9a-f]{64}$/.test(EXPECTED_GENESIS)) {
    throw new Error("COSMIRA_EXPECTED_GENESIS must be set to the verified COSMIRA genesis hash before enabling the API.");
  }
  const [chain, network, genesis] = await Promise.all([
    rpc("getblockchaininfo"),
    rpc("getnetworkinfo"),
    rpc("getblockhash", [0])
  ]);
  if (genesis.toLowerCase() !== EXPECTED_GENESIS) throw new Error("Connected node genesis hash does not match COSMIRA.");
  if (!Number.isSafeInteger(chain.blocks) || chain.blocks < 0) throw new Error("Invalid node block height.");
  if (typeof chain.bestblockhash !== "string" || !/^[0-9a-f]{64}$/i.test(chain.bestblockhash)) {
    throw new Error("Invalid node best block hash.");
  }
  return {
    chain: "cosmira",
    ticker: "CMR",
    max_supply: MAX_SUPPLY,
    blocks: chain.blocks,
    best_block_hash: chain.bestblockhash,
    connections: Number.isSafeInteger(network.connections) ? network.connections : 0,
    synced: chain.initialblockdownload === false
  };
}

const server = http.createServer(async (req, res) => {
  if (!cors(req, res)) return send(res, 403, { error: "Origin not allowed." });
  if (req.method === "OPTIONS") {
    res.writeHead(204, { "Content-Length": "0" });
    return res.end();
  }
  if (req.method !== "GET") return send(res, 405, { error: "Method not allowed." });
  if (!rateAllowed(req)) return send(res, 429, { error: "Rate limit exceeded." });
  const url = new URL(req.url || "/", "http://localhost");
  try {
    if (url.pathname === "/health") return send(res, 200, { service: "cosmira-readonly-gateway", ok: true });
    if (url.pathname === "/v1/status") return send(res, 200, await status());
    if (/^\/v1\/address\/[^/]+\/balance$/.test(url.pathname)) {
      return send(res, 501, { error: "Address balance indexing is not implemented. No balance will be fabricated." });
    }
    return send(res, 404, { error: "Not found." });
  } catch (error) {
    // Never expose RPC credentials, filesystem paths, or internal exception details.
    return send(res, 503, { error: "COSMIRA node is not ready or failed identity verification." });
  }
});

server.listen(PORT, HOST, () => {
  process.stdout.write("COSMIRA read-only gateway listening on " + HOST + ":" + PORT + "\n");
});
