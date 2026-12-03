/*
 * COSMIRA read-only public API client.
 * The browser talks only to a dedicated HTTPS gateway, never directly to node RPC.
 * No RPC username/password, seed phrase, private key, or signing key belongs here.
 */
const CONFIG = Object.freeze({
  apiBase: document.querySelector('meta[name="cosmira-api-base"]')?.content?.trim() || "",
  expectedChain: "cosmira",
  expectedTicker: "CMR",
  expectedMaxSupply: "1000000000",
  timeoutMs: 8000
});

export class CosmiraApiError extends Error {
  constructor(message) { super(message); this.name = "CosmiraApiError"; }
}

async function getJson(path) {
  if (!CONFIG.apiBase) throw new CosmiraApiError("COSMIRA API gateway is not configured yet.");
  const base = new URL(CONFIG.apiBase);
  if (base.protocol !== "https:" && base.hostname !== "localhost" && base.hostname !== "127.0.0.1") {
    throw new CosmiraApiError("The COSMIRA API must use HTTPS.");
  }
  const url = new URL(path, base.href.endsWith("/") ? base : base.href + "/");
  if (url.origin !== base.origin) throw new CosmiraApiError("Blocked cross-origin API path.");
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), CONFIG.timeoutMs);
  try {
    const response = await fetch(url, {
      method: "GET",
      headers: { "Accept": "application/json" },
      credentials: "omit",
      cache: "no-store",
      redirect: "error",
      signal: controller.signal
    });
    if (!response.ok) throw new CosmiraApiError("COSMIRA API returned HTTP " + response.status + ".");
    const type = response.headers.get("content-type") || "";
    if (!type.toLowerCase().includes("application/json")) throw new CosmiraApiError("COSMIRA API did not return JSON.");
    return await response.json();
  } catch (error) {
    if (error.name === "AbortError") throw new CosmiraApiError("COSMIRA API request timed out.");
    if (error instanceof CosmiraApiError) throw error;
    throw new CosmiraApiError("Cannot reach the COSMIRA API gateway.");
  } finally {
    clearTimeout(timer);
  }
}

export async function getNetworkStatus() {
  const data = await getJson("v1/status");
  if (data.chain !== CONFIG.expectedChain) throw new CosmiraApiError("Wrong network: expected COSMIRA.");
  if (data.ticker !== CONFIG.expectedTicker) throw new CosmiraApiError("Wrong asset ticker returned by API.");
  if (String(data.max_supply) !== CONFIG.expectedMaxSupply) throw new CosmiraApiError("Supply mismatch: expected 1,000,000,000 CMR.");
  if (!Number.isSafeInteger(data.blocks) || data.blocks < 0) throw new CosmiraApiError("Invalid block height from API.");
  if (typeof data.best_block_hash !== "string" || !/^[0-9a-f]{64}$/i.test(data.best_block_hash)) {
    throw new CosmiraApiError("Invalid best block hash from API.");
  }
  return Object.freeze({
    chain: data.chain,
    ticker: data.ticker,
    maxSupply: data.max_supply,
    blocks: data.blocks,
    bestBlockHash: data.best_block_hash,
    connections: Number.isSafeInteger(data.connections) && data.connections >= 0 ? data.connections : null,
    synced: data.synced === true
  });
}

export async function getAddressBalance(address) {
  if (typeof address !== "string" || address.length < 8 || address.length > 128) {
    throw new CosmiraApiError("Invalid COSMIRA address.");
  }
  const data = await getJson("v1/address/" + encodeURIComponent(address) + "/balance");
  if (data.ticker !== CONFIG.expectedTicker || typeof data.confirmed !== "string" ||
      !/^(0|[1-9][0-9]*)(\.[0-9]{1,6})?$/.test(data.confirmed)) {
    throw new CosmiraApiError("Invalid balance response.");
  }
  return Object.freeze({ confirmed: data.confirmed, ticker: data.ticker });
}
