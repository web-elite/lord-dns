#!/usr/bin/env bash
set -Eeuo pipefail
[[ "$EUID" -eq 0 ]] || { echo "Run with sudo."; exit 1; }
ROOT=/opt/lord-dns
if [[ ! -d "$ROOT/.git" ]]; then
  apt-get update
  apt-get install -y --no-install-recommends git ca-certificates curl
  rm -rf "$ROOT"
  git clone --depth 1 https://github.com/web-elite/lord-dns.git "$ROOT"
fi
cd "$ROOT"
exec bash deploy/install.sh
