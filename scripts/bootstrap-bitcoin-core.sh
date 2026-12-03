#!/usr/bin/env bash
# COSMIRA upstream source bootstrap.
# Fetches a pinned Bitcoin Core release for local development.
# This does NOT create CMR, change consensus rules, or launch a network.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VENDOR_DIR="${ROOT_DIR}/vendor"
DEST="${VENDOR_DIR}/bitcoin-core"
UPSTREAM_URL="https://github.com/bitcoin/bitcoin.git"
UPSTREAM_TAG="v31.3"

if ! command -v git >/dev/null 2>&1; then
  echo "ERROR: Git is required. Install Git and try again." >&2
  exit 1
fi

mkdir -p "${VENDOR_DIR}"

if [ -e "${DEST}" ]; then
  echo "ERROR: ${DEST} already exists. Move it aside or remove it after checking its contents." >&2
  exit 1
fi

echo "Cloning Bitcoin Core tag ${UPSTREAM_TAG}..."
git clone --depth 1 --branch "${UPSTREAM_TAG}" "${UPSTREAM_URL}" "${DEST}"

echo
echo "Fetched source revision:"
git -C "${DEST}" describe --tags --always
git -C "${DEST}" rev-parse HEAD

echo
echo "IMPORTANT:"
echo "- This is an upstream source baseline, not COSMIRA software yet."
echo "- No CMR supply, genesis block, addresses, or consensus changes are applied."
echo "- Review the upstream release signature and license before production use."
echo "- Do not deploy a public network from this baseline."
